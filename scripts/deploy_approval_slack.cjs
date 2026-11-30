/* eslint-disable no-restricted-syntax, no-await-in-loop -- GitHub and Slack calls run one at a time on purpose: keeps request rates low and DMs in order */
// Slack DMs for deploy pipeline runs waiting on an approval gate (impl_gate / prod_gate).
//
// Used from actions/github-script in two places:
//   - deploy_to_environment.yml: notifyAwaitingApproval() DMs as soon as a gate starts waiting
//   - deploy_approval_reminders.yml (cron): sendReminders() DMs again each hour the gate is still waiting
//
// Who gets the DM: whoever merged each PR included in the deploy. We use a merge queue, so the push
// actor is github-merge-queue[bot]; the person is the actor on the PR's "merged" timeline event.
//
// Config (repo settings):
//   secrets.SLACK_BOT_TOKEN  Slack app bot token with chat:write (posting to a user ID opens a DM)
//   vars.SLACK_USER_IDS      JSON map of GitHub login -> Slack member ID, e.g. {"octocat":"U0123ABCD"}
//
// Only GitHub's generic `github.request` is used so the module can be dry-run locally (DRY_RUN=1).

const PIPELINE_WORKFLOW = 'deploy_pipeline.yml';
const REMINDER_WORKFLOW = 'deploy_approval_reminders.yml';
const GATE_JOB_PATTERN = /^deploy_(\w+) \/ confirm_deploy$/;
const MERGE_QUEUE_BOT = 'github-merge-queue[bot]';
const MAX_COMMITS = 50;
const HOUR_MS = 60 * 60 * 1000;

// Reminders only go out on weekdays 8am-6pm ET so a gate left overnight doesn't DM people every
// hour; the first reminder of the morning says how long it has been waiting.
const BUSINESS_HOURS = {
  timeZone: 'America/New_York',
  startHour: 8,
  endHour: 18
};

function isBusinessHours(date) {
  const parts = Object.fromEntries(
    new Intl.DateTimeFormat('en-US', {
      timeZone: BUSINESS_HOURS.timeZone,
      weekday: 'short',
      hour: 'numeric',
      hourCycle: 'h23'
    })
      .formatToParts(date)
      .map(p => [p.type, p.value])
  );
  const hour = Number(parts.hour);
  return (
    !['Sat', 'Sun'].includes(parts.weekday) &&
    hour >= BUSINESS_HOURS.startHour &&
    hour < BUSINESS_HOURS.endHour
  );
}

function hoursWaiting(waitStart, at) {
  return Math.floor((at - waitStart) / HOUR_MS);
}

// A reminder is due when the wait has crossed a new whole hour since the previous cron tick. Using
// the previous tick (not a fixed window) keeps this correct when GitHub runs the cron late or
// unevenly. If the previous tick was outside business hours, the first tick back in sends one.
function reminderDue(waitStart, previousTick, now) {
  if (!isBusinessHours(now)) return false;
  const hours = hoursWaiting(waitStart, now);
  if (hours < 1) return false;
  return (
    hours > hoursWaiting(waitStart, previousTick) ||
    !isBusinessHours(previousTick)
  );
}

function formatDuration(ms) {
  const totalMinutes = Math.floor(ms / 60000);
  const hours = Math.floor(totalMinutes / 60);
  const minutes = totalMinutes % 60;
  return hours > 0 ? `${hours}h ${minutes}m` : `${minutes}m`;
}

function repoParams(context) {
  return { owner: context.repo.owner, repo: context.repo.repo };
}

async function getRun(github, context, runId) {
  const { data } = await github.request(
    'GET /repos/{owner}/{repo}/actions/runs/{run_id}',
    {
      ...repoParams(context),
      run_id: runId
    }
  );
  return data;
}

// Gate jobs on a run that are currently waiting for approval, with the environment and wait start.
async function waitingGates(github, context, runId) {
  const { data } = await github.request(
    'GET /repos/{owner}/{repo}/actions/runs/{run_id}/jobs',
    {
      ...repoParams(context),
      run_id: runId,
      per_page: 100
    }
  );
  return data.jobs
    .filter(job => job.status === 'waiting' && GATE_JOB_PATTERN.test(job.name))
    .map(job => ({
      env: job.name.match(GATE_JOB_PATTERN)[1],
      waitStart: new Date(job.created_at)
    }));
}

// The head SHA of the last pipeline run that finished successfully, i.e. what's already deployed.
async function lastDeployedSha(github, context, beforeRunId) {
  const { data } = await github.request(
    'GET /repos/{owner}/{repo}/actions/workflows/{workflow_id}/runs',
    {
      ...repoParams(context),
      workflow_id: PIPELINE_WORKFLOW,
      status: 'success',
      branch: 'main',
      per_page: 10
    }
  );
  const previous = data.workflow_runs.find(run => run.id < beforeRunId);
  return previous ? previous.head_sha : null;
}

// PRs included in this run: everything merged since the last successful deploy. Falls back to just
// the head commit's PR if the comparison isn't available.
async function pullRequestsForRun(github, context, run) {
  let shas = [run.head_sha];
  const baseSha = await lastDeployedSha(github, context, run.id);
  if (baseSha) {
    try {
      const { data } = await github.request(
        'GET /repos/{owner}/{repo}/compare/{basehead}',
        {
          ...repoParams(context),
          basehead: `${baseSha}...${run.head_sha}`
        }
      );
      if (data.commits.length > 0) {
        shas = data.commits.slice(-MAX_COMMITS).map(c => c.sha);
      }
    } catch (error) {
      // fall back to the head commit only
    }
  }

  const prs = new Map();
  for (const sha of shas) {
    const { data } = await github.request(
      'GET /repos/{owner}/{repo}/commits/{commit_sha}/pulls',
      {
        ...repoParams(context),
        commit_sha: sha
      }
    );
    for (const pr of data) {
      if (pr.merged_at && !prs.has(pr.number)) prs.set(pr.number, pr);
    }
  }
  return [...prs.values()];
}

// The person who merged a PR. With the merge queue, the "merged" event's actor is the person who
// queued it; if that's ever the bot, use whoever added it to the queue, then the PR author.
async function mergerLogin(github, context, pr) {
  const events = [];
  for (let page = 1; page <= 5; page += 1) {
    const { data } = await github.request(
      'GET /repos/{owner}/{repo}/issues/{issue_number}/timeline',
      {
        ...repoParams(context),
        issue_number: pr.number,
        per_page: 100,
        page
      }
    );
    events.push(...data);
    if (data.length < 100) break;
  }
  const lastActor = eventName =>
    events
      .filter(
        e =>
          e.event === eventName && e.actor && e.actor.login !== MERGE_QUEUE_BOT
      )
      .map(e => e.actor.login)
      .pop();
  return (
    lastActor('merged') || lastActor('added_to_merge_queue') || pr.user.login
  );
}

// Group a run's PRs by who merged them, so each person gets one DM listing their PRs.
async function recipientsForRun(github, context, run) {
  const prs = await pullRequestsForRun(github, context, run);
  const byLogin = new Map();
  for (const pr of prs) {
    const login = await mergerLogin(github, context, pr);
    if (!byLogin.has(login)) byLogin.set(login, []);
    byLogin.get(login).push(pr);
  }
  return byLogin;
}

function buildMessage({ env, run, prs, waitedMs }) {
  const envName = env.charAt(0).toUpperCase() + env.slice(1);
  const status =
    waitedMs === undefined
      ? `:hourglass_flowing_sand: The *${envName}* deploy is waiting for approval.`
      : `:alarm_clock: The *${envName}* deploy has been waiting for approval for *${formatDuration(waitedMs)}*.`;
  const prLines = prs
    .map(pr => `• <${pr.html_url}|#${pr.number}> ${pr.title}`)
    .join('\n');
  return [
    status,
    `It includes your merge:\n${prLines}`,
    `<${run.html_url}|Review the pipeline run> (approval comes from the mint team).`
  ].join('\n\n');
}

async function postSlackDM(core, slackId, text) {
  if (process.env.DRY_RUN === '1') {
    core.info(`[dry run] DM to ${slackId}:\n${text}`);
    return;
  }
  const response = await fetch('https://slack.com/api/chat.postMessage', {
    method: 'POST',
    headers: {
      Authorization: `Bearer ${process.env.SLACK_BOT_TOKEN}`,
      'Content-Type': 'application/json; charset=utf-8'
    },
    body: JSON.stringify({ channel: slackId, text, unfurl_links: false })
  });
  const body = await response.json();
  if (!body.ok) throw new Error(`Slack chat.postMessage failed: ${body.error}`);
}

function slackIdsFromEnv(core) {
  try {
    return JSON.parse(process.env.SLACK_USER_IDS || '{}');
  } catch (error) {
    core.warning('SLACK_USER_IDS is not valid JSON; no DMs will be sent');
    return {};
  }
}

// DM everyone with a merge in this run about one waiting gate. Never fails the calling job: a Slack
// problem shouldn't block or fail a deploy.
async function dmRecipients({ github, context, core, run, env, waitedMs }) {
  if (!process.env.SLACK_BOT_TOKEN && process.env.DRY_RUN !== '1') {
    core.warning('SLACK_BOT_TOKEN is not set; skipping deploy approval DMs');
    return;
  }
  const slackIds = slackIdsFromEnv(core);
  const recipients = await recipientsForRun(github, context, run);
  if (recipients.size === 0) core.info(`No merged PRs found for run ${run.id}`);

  for (const [login, prs] of recipients) {
    const slackId = slackIds[login];
    if (!slackId) {
      core.warning(
        `No Slack ID for GitHub user ${login}; add them to the SLACK_USER_IDS variable`
      );
    } else {
      try {
        await postSlackDM(
          core,
          slackId,
          buildMessage({ env, run, prs, waitedMs })
        );
        core.info(`DMed ${login} about the ${env} gate on run ${run.id}`);
      } catch (error) {
        core.warning(`Couldn't DM ${login}: ${error.message}`);
      }
    }
  }
}

// Called from deploy_to_environment.yml alongside confirm_deploy, when a gate starts waiting.
async function notifyAwaitingApproval({ github, context, core, env }) {
  try {
    const run = await getRun(github, context, context.runId);
    await dmRecipients({ github, context, core, run, env });
  } catch (error) {
    core.warning(`Deploy approval notification failed: ${error.message}`);
  }
}

// When the previous reminder cron run started, so we only remind on hours crossed since then.
async function previousReminderTick(github, context, now) {
  // first ever tick (or the lookup fails): look back one cron interval
  const fallback = new Date(now - 15 * 60 * 1000);
  try {
    const { data } = await github.request(
      'GET /repos/{owner}/{repo}/actions/workflows/{workflow_id}/runs',
      {
        ...repoParams(context),
        workflow_id: REMINDER_WORKFLOW,
        event: 'schedule',
        per_page: 5
      }
    );
    const previous = data.workflow_runs.find(run => run.id !== context.runId);
    return previous
      ? new Date(previous.run_started_at || previous.created_at)
      : fallback;
  } catch (error) {
    return fallback;
  }
}

// Called from the reminder cron: DM again for every gate still waiting that has crossed an hour.
async function sendReminders({ github, context, core, now = new Date() }) {
  const previousTick = await previousReminderTick(github, context, now);

  // A run sitting at a gate reports "waiting"; also check in_progress runs in case a later stage is
  // waiting while the run reports in progress. waitingGates() only returns jobs actually waiting.
  const runs = new Map();
  for (const status of ['waiting', 'in_progress']) {
    const { data } = await github.request(
      'GET /repos/{owner}/{repo}/actions/workflows/{workflow_id}/runs',
      {
        ...repoParams(context),
        workflow_id: PIPELINE_WORKFLOW,
        status,
        per_page: 20
      }
    );
    data.workflow_runs.forEach(run => runs.set(run.id, run));
  }

  for (const run of runs.values()) {
    try {
      const gates = await waitingGates(github, context, run.id);
      for (const gate of gates) {
        if (reminderDue(gate.waitStart, previousTick, now)) {
          await dmRecipients({
            github,
            context,
            core,
            run,
            env: gate.env,
            waitedMs: now - gate.waitStart
          });
        } else {
          core.info(
            `Run ${run.id} ${gate.env}: waiting ${formatDuration(now - gate.waitStart)}, no reminder due`
          );
        }
      }
    } catch (error) {
      core.warning(`Reminder for run ${run.id} failed: ${error.message}`);
    }
  }
}

module.exports = {
  notifyAwaitingApproval,
  sendReminders,
  // exported for tests
  buildMessage,
  formatDuration,
  isBusinessHours,
  reminderDue,
  mergerLogin,
  recipientsForRun
};
