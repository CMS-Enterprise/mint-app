# 🏭 Faktory 🏭
[Faktory](https://github.com/contribsys/faktory) is our worker server that queues background jobs for processing.

### There are 3 parts to Faktory
1. The [Faktory Server](https://github.com/contribsys/faktory) is a standalone work server that queues jobs for workers to fetch and execute.
3. The [Faktory Client](https://github.com/contribsys/faktory/blob/main/client/client.go) handles server config/stats and pushing jobs.
2. The [Faktory Worker](https://github.com/contribsys/faktory_worker_go) handles fetching and processing jobs from the Faktory Server.

### What should be a background job?
- Anything and everything that can be done asynchronously.
  - Sending emails/notifications
  - Data processing
  - Report/File generation
  - Long running processes
  - CPU intensive tasks
  - Scheduled tasks
  - Ask yourself - "Can/Should this feature be done in the background? 🤔"
s
## 🏗 Config

### 🚢 Ports
**NOTE:** These ports are password protected in `production` set by the `FAKTORY_PASSWORD` environment variable.

1. `7419` - A `TCP` connection that the [Faktory Worker Protocol (FWP)](https://github.com/contribsys/faktory/blob/main/docs/protocol-specification.md) server listens on.
  - In deployed environments, only the mint-app tasks can reach it, not the CMS VPN. To push a job from your machine, see [Pushing a job to a deployed environment](#-pushing-a-job-to-a-deployed-environment).
2. `7420` - The Web UI.
  - In deployed environments, Faktory sits behind an internal load balancer (`mint-faktory-<env>-nlb-int`), so the web UI is only reachable while you're on the CMS VPN. It isn't reachable from the public internet.
  - To open it, connect to the CMS VPN, find the internal load balancer's DNS name (EC2 → Load Balancers → `mint-faktory-<env>-nlb-int`, or the `faktory_internal_nlb_dns_name` output in mint-infra), and go to `http://<dns name>:7420`. Log in with any username and that environment's `FAKTORY_PASSWORD` (from `s3://<td-env-bucket>/mint-faktory-<env>.env`).
    

### 🎛 Environment Variables
Faktory Server:
- `FAKTORY_ENV`: The environment to start the server in: `development` (default), `staging`, or `production`.\
   **NOTE:** We only pay for connections used on `production` servers. Other environments have limitations: [Faktory Docs](https://github.com/contribsys/faktory/wiki/Administration).

- `FAKTORY_LICENSE`: The enterprise license key.
- `REDIS_URL`: The URL to the remote Redis instance. [Faktory Docs](https://github.com/contribsys/faktory/wiki/Ent-Remote-Redis).

Faktory Server and MINT App:
- `FAKTORY_PASSWORD`: The password set to access ports 7419 and 7420.

MINT App:
- `FAKTORY_URL`: The `TCP` URL of the Faktory Server with the port the [FWP](https://github.com/contribsys/faktory/blob/main/docs/protocol-specification.md) is listening on e.g. `tcp://:{FAKTORY_PASSWORD}@faktory.example.com:7419`.
- `FAKTORY_CONNECTIONS`: Number of connection pools. Our license is limited to 100 connections across production environments.
- `FAKTORY_PROCESS_JOBS`: If queued jobs should be processed.

### ⏲ Cron Jobs
[Cron Jobs](https://github.com/contribsys/faktory/wiki/Ent-Cron) are configured using `.toml` files that are loaded into the server's config before serving:
- Production: `/etc/faktory/conf.d`
- Development: `~/.faktory/conf.d`

You can add as many `.toml` files as you want in `conf.d`.

Each `cron` job begins with `[[cron]]` element declaration.

```toml
# NOTE: Indentation does not matter but newlines do

[[cron]]
  schedule = "*/5 * * * *" # The schedule in crontab format
  [cron.job]
    type = "DailyDigestCronJob" # The job the that will get enqueued on schedule
    queue = "critical" # The queue to place the job in

[[cron]]
  schedule = "12 * * * *"
  [cron.job]
    type = "HourlyReport"
    retry = 3
```

### 💻 Local
Ensure `.envrc` and `.envrc.local` equate to (override default values in `.envrc.local`):
```bash
export FAKTORY_URL=tcp://faktory:7419
export FAKTORY_CONNECTIONS=20
export FAKTORY_PROCESS_JOBS=true
```

- Docker Compose is used to set up and run the Faktory Server locally.
- The first time you run `scripts/dev up` it will ask you for username and password to `docker.contribsys.com`. These credentials are in 1Password.
- Web UI will be at `localhost:7420`.

#### Troubleshooting:
- Processes aren't running.
  - Ensure `FAKTORY_PROCESS_JOBS` is set to true
  - Ensure `FAKTORY_CONNECTIONS` is set to at least 15-20. If there aren't enough connections jobs could get "stuck".
  - Ensure that you are running in the `local` environment (`APP_ENV=local`).
  - Navigate to `localhost:7420/busy` and check the `Processes` section. If processes are running you should see something like:
    | ID              | Name                           | Started     | Connections | RSS  | Busy |
    | --------------- | ------------------------------ | ----------- | ----------- | ---- | ---- |
    | `5kjvidc2pd30a` |`ede07db6519a:1850 golang-1.6.0` |`2 mins ago` | `20`        | `0 KB` | `0` |
  - ☢️ Nuclear option - It may be necessary to clean docker and rebuild. Ensure your `mint-app` containers are stopped then run `docker system prune --volumes`


### 🧪 Testing
- Worker processes should **NOT** be running in `testing`.
- Ensure that tests are run in the `testing` environment `APP_ENV=testing scripts/dev test:go`

### 🚀 Production
#### **CRON Jobs:** 
   For local testing, the cron job is configured in `cron.toml`. However in deployed environments, the TOML is represented as a base64 encoded environment variable (`FAKTORY_CRON_TOML_BASE64`). To add the new cron job, `1.` Decode the current TOML from BASE64 `2.` Update the TOML to include the new cron job configuration `3.` Encode the updated TOML to BASE64. `4.` Upload the updated ENV file to the correct environment, and update the service (either update the service and force a new deployment, or trigger the pipeline)

   You can use the command line tool `base64` to encode and decode the string, or use a GUI tool. If you encrypt a file to use as the base64 string, make sure you first decode the existing TOML. The local `cron.toml` doesn't necessarily match what is deployed.

   ```
    "aGVsbG8K" | base64 --decode  
    hello

    echo Why hello there | base64 
    V2h5CmhlbGxvCnRoZXJlCg==

    for a file
    base64 -i .faktory/conf.d/cron.toml
    W1tjcm9uXV0KICBzY2hlZHVsZSA9ICIqLzUgKiAqICogKiIKICBbY3Jvbi5qb2JdCiAgICB0eXBlID0gIkRhaWx5RGlnZXN0Q3JvbkpvYiIKICAgIHF1ZXVlID0gImNyaXRpY2FsIgo=
   ```

#### Redis:
In deployed environments the Redis location is configured through the `REDIS_URL` environment variable.

#### License:
The Faktory license is provided through the `FAKTORY_LICENSE` environment variable.


Faktory Docs:
- [ECS](https://github.com/contribsys/faktory/wiki/AWS-ECS)
- [Installation](https://github.com/contribsys/faktory/wiki/Ent-Installation)
- [Docker](https://github.com/contribsys/faktory/wiki/Docker)

### 🛰 Pushing a job to a deployed environment
Use this to run a job now in dev or another lower environment, e.g. to test a cron job without waiting for its schedule.

**Why the security group step:** the web UI can't add jobs to a queue, so you push them with `scripts/dev faktory:push_job`, which talks to port `7419`. In deployed environments the Faktory load balancer's security group only lets the mint-app tasks reach `7419`; the CMS VPN can only reach the web UI on `7420`. So you add a temporary rule that lets the VPN reach `7419`, push the job, and remove the rule. The port is still password protected while the rule is in place. The rule is a manual change outside the Terraform in mint-infra, so always remove it.

Avoid doing this in `prod`.

**You need:**
- The CMS VPN.
- AWS credentials for that environment's account with permission to change security groups (the read-only role can't).
- The region set with `AWS_REGION`, which wins over `AWS_DEFAULT_REGION`.

1. Look up the environment's values:
   ```sh
   export AWS_REGION=us-east-1
   ENV=dev
   LB_NAME=mint-faktory-$ENV-nlb-int
   SG=$(aws elbv2 describe-load-balancers --names $LB_NAME --query 'LoadBalancers[0].SecurityGroups[0]' --output text)
   HOST=$(aws elbv2 describe-load-balancers --names $LB_NAME --query 'LoadBalancers[0].DNSName' --output text)
   # the VPN prefix list that the web UI (7420) rule already allows
   VPN_PL=$(aws ec2 describe-security-group-rules --filters Name=group-id,Values=$SG \
     --query 'SecurityGroupRules[?!IsEgress && FromPort==`7420`].PrefixListId | [0]' --output text)
   BUCKET=$(aws s3 ls | awk '/td-env-bucket/ {print $3}')
   FAKTORY_PASSWORD=$(aws s3 cp s3://$BUCKET/mint-faktory-$ENV.env - | grep '^FAKTORY_PASSWORD=' | cut -d= -f2- | tr -d '"')
   ```
2. Open `7419` to the VPN:
   ```sh
   RULE=$(aws ec2 authorize-security-group-ingress --group-id $SG \
     --ip-permissions "IpProtocol=tcp,FromPort=7419,ToPort=7419,PrefixListIds=[{PrefixListId=$VPN_PL,Description=\"TEMP faktory push from VPN\"}]" \
     --query 'SecurityGroupRules[0].SecurityGroupRuleId' --output text) && echo "added $RULE"
   ```
3. Push the job:
   ```sh
   FAKTORY_URL="tcp://:$FAKTORY_PASSWORD@$HOST:7419" scripts/dev faktory:push_job <job_name> [job args...]
   ```
   - **Job names:** a job can be pushed if it's registered in `Work()` in `pkg/worker/worker.go`. Each `Name` there is a `...JobName` constant defined next to the job's function in `pkg/worker`, and its string value is what you pass as `<job_name>`. To list them:
     ```sh
     grep -rhoE 'JobName[[:space:]]+(string[[:space:]]+)?=[[:space:]]+"[A-Za-z]+"' pkg/worker | sed -E 's/.*"(.*)"/\1/' | sort
     ```
     Skip the `...BatchJobSuccess` callbacks; Faktory runs those when a batch finishes.
   - **Job arguments:** the job function's comment lists its arguments, e.g. `UpdateUserAccountJob` takes a username. A `...CronJob` (the same names as the Cron page in the web UI) takes no arguments and queues its own follow-up jobs, the same as when it runs on schedule.

   If it worked, it prints `pushed job ... to critical queue`. Watch the job in the web UI at `http://$HOST:7420`. A job that failed shows up under Retries or Dead.
4. **Always** remove the rule, even if the push failed:
   ```sh
   aws ec2 revoke-security-group-ingress --group-id $SG --security-group-rule-ids $RULE
   # $RULE is gone if you're in a new shell; find leftover rules by description:
   aws ec2 describe-security-group-rules --filters Name=group-id,Values=$SG \
     --query "SecurityGroupRules[?Description=='TEMP faktory push from VPN'].SecurityGroupRuleId" --output text
   ```

**Troubleshooting:**
- `read: connection reset by peer`: the `7419` rule isn't in place.
- `InvalidGroup.NotFound`: wrong region or account. Check with `aws sts get-caller-identity` and `echo $AWS_REGION`.
- `UnauthorizedOperation`: your role can't change security groups.

## ⚙️ Jobs

1. Create your job function. This is the function that will be called when your job is processed.
   - Parameters of `(ctx context.Context, args ...interface{})` are required. Nothing less, nothing more.
   - Pass your arguments in `args`. `args` must be `JSON` serializable.
   - Function must return type `error`.
      ```go
      func (w *Worker) MyJob(ctx context.Context, args ...interface{}) error {
        return nil
      }
      ```
2. Register your job in the `Work()` function located in [`pkg/worker/worker.go`](../pkg/worker/worker.go#L48):
   - Use function name as "name" of job to easily identify jobs when creating and pushing new jobs.
      ```go
      func (w *Worker) Work() {
          .
          .
          .

          mgr.Register("MyJob", w.MyJob)

          .
          .
          .
      }
      ```

3. Pushing jobs:
   - Inside app code. 🚨 This method should NOT be used inside another job 🚨:
      ```go
      import (
        faktory "github.com/contribsys/faktory/client"
      )

      client, err := faktory.Open()
      job := faktory.NewJob("MyJob", args)
      err = client.Push(job)

      // 🚨 client instances are NOT safe to share. 🚨
      // If sharing is needed use a Pool of clients:

      pool, err := faktory.NewPool(5)
      if err != nil {
        return err
      }

      err = pool.With(func(cl *faktory.Client) error {
        job := faktory.NewJob("MyJob", args)
        return cl.Push(job)
      })
      ```
   - Inside of another job use context helper:
      ```go
      func(w *Worker) MyOtherJob(ctx context.Context, args ...interface{}) error {
        helper := worker.HelperFor(ctx)

        return helper.With(func(cl *faktory.Client) error {
          job := faktory.MyJob("MyJob", args)
          return cl.Push(job)
        })
      }
      ```

      ## Existing Jobs [doc](../pkg/worker/jobs.md)
      1. [Analyzed Audit](../pkg/worker/jobs.md#analyzed-audit)
      2. [Translated Audit](../pkg/worker/jobs.md#audit-translation)
