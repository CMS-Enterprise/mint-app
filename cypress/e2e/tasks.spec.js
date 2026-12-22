describe('Tasks page', () => {
  beforeEach(() => {
    cy.localLogin({ name: 'MINT' });
    cy.visit('/');
  });

  it('shows current tasks for Empty Plan', () => {
    cy.enterModelPlanCollaborationArea('Empty Plan');

    cy.contains('button', /See all \(5\)/).should('be.visible');

    cy.contains('button', /See all \(\d+\)/).click();

    cy.url().should('include', '/collaboration-area/tasks');
    cy.get('[data-testid="tasks-page"]').should('be.visible');
    cy.get('[data-testid="model-plan-name"]').contains('Empty Plan');

    cy.contains('h3', 'Start your Model Plan').should('be.visible');
    cy.contains('h3', 'Start your data exchange approach').should('be.visible');
    cy.contains('h3', 'Complete your waiver assessment survey').should(
      'be.visible'
    );
    cy.contains('h3', 'Start your model-to-operations matrix (MTO)').should(
      'be.visible'
    );
  });

  it('opens Tasks page from collaboration area; Enhancing Oncology matches seeded task statuses', () => {
    cy.enterModelPlanCollaborationArea('Enhancing Oncology Model');

    cy.contains('button', /See all \(\d+\)/).click();

    cy.url().should('include', '/collaboration-area/tasks');

    cy.get('[data-testid="tasks-page"]').should('be.visible');
    cy.contains('h1', 'Tasks');
    cy.get('[data-testid="model-plan-name"]').contains(
      'Enhancing Oncology Model'
    );

    cy.get('[data-testid="current-tab"]')
      .should('be.visible')
      .invoke('text')
      .should('match', /Current tasks \(\d+\)/);

    cy.contains('h3', 'Iterate on your Model Plan').should('be.visible');
    cy.contains('h3', 'Start your model-to-operations matrix (MTO)').should(
      'be.visible'
    );

    cy.get('[data-testid="completed-tab"]')
      .should('be.visible')
      .invoke('text')
      .should('match', /Completed tasks \(0\)/);

    cy.get('[data-testid="completed-tab"]').click();

    cy.contains('h4', 'There are no completed tasks yet.').should('be.visible');
    cy.contains('Once you complete a task, it will appear here.').should(
      'be.visible'
    );

    cy.get('[data-testid="current-tab"]').click();

    cy.contains('h3', 'Iterate on your Model Plan')
      .closest('.collaboration-area__card')
      .contains('button', 'Continue')
      .click();

    cy.location('pathname').should(
      'match',
      /\/models\/[^/]+\/collaboration-area\/model-plan$/
    );

    cy.go('back');

    cy.contains('h3', 'Start your model-to-operations matrix (MTO)')
      .closest('.collaboration-area__card')
      .contains('button', 'Start')
      .click();

    // Base path navigates to /matrix; MTOHome adds view (and page) to search — not part of pathname.
    cy.location('pathname').should(
      'match',
      /\/models\/[^/]+\/collaboration-area\/model-to-operations\/matrix$/
    );
    cy.location('search').should('include', 'view=milestones');
  });

  it('Plan with Data Exchange shows a completed task on the Completed tab', () => {
    cy.enterModelPlanCollaborationArea('Plan with Data Exchange');

    cy.contains('button', /See all \(\d+\)/).click();

    cy.location('pathname').should(
      'match',
      /\/models\/[^/]+\/collaboration-area\/tasks$/
    );

    cy.get('[data-testid="completed-tab"]').click();

    cy.url().should('include', 'tab=completed');

    cy.contains('h3', 'Finalize your data exchange approach').should(
      'be.visible'
    );
  });

  it('adds an approved ICIP from the task card, then marks the task complete and to-do', () => {
    cy.enterModelPlanCollaborationArea('Plan with Data Exchange');

    cy.contains('button', /See all \(\d+\)/).click();

    // If a previous failed run left the task Completed (cleanup below is skipped when an
    // assertion fails), revert it to to-do first so the search below can find it.
    cy.get('[data-testid="completed-tab"]').click();
    cy.url().should('include', 'tab=completed');

    cy.get('body').then($body => {
      if ($body.find('h3:contains("Add approved ICIP")').length > 0) {
        cy.contains('h3', 'Add approved ICIP')
          .closest('.collaboration-area__card')
          .contains('button', 'Mark this task to do')
          .click();

        cy.get('[data-testid="toast-success"]').contains(
          'Add approved ICIP is now to-do.'
        );
        cy.contains('h3', 'Add approved ICIP').should('not.exist');
      }
    });

    // Approved ICIP is UPCOMING until clearance starts, so it lives on the Upcoming tab.
    // Marking it to-do (the cleanup below) persists TO_DO rather than UPCOMING, so on a
    // retry without a DB reset the card sits on the Current tab instead.
    cy.get('[data-testid="upcoming-tab"]').click();
    cy.url().should('include', 'tab=upcoming');

    cy.get('body').then($body => {
      if ($body.find('h3:contains("Add approved ICIP")').length === 0) {
        cy.get('[data-testid="current-tab"]').click();
      }
    });

    cy.contains('h3', 'Add approved ICIP')
      .closest('.collaboration-area__card')
      .as('icipCard');

    cy.get('@icipCard')
      .contains('button', /Upload to ICIP repository on SharePoint/i)
      .should('be.visible');

    // Primary action opens Add document with Final ICIP preselected
    cy.get('@icipCard').contains('button', 'Add ICIP').click();

    cy.location('pathname').should(
      'match',
      /\/models\/[^/]+\/collaboration-area\/documents\/add-document$/
    );
    cy.contains('h1', 'Add a document');
    cy.contains('.usa-radio', 'Final ICIP').find('input').should('be.checked');

    cy.go('back');

    // Mark complete: success toast, then the task moves to the Completed tab
    cy.contains('h3', 'Add approved ICIP')
      .closest('.collaboration-area__card')
      .contains('label', 'Mark this task complete')
      .click();

    cy.get('[data-testid="toast-success"]').contains(
      'Add approved ICIP is now complete.'
    );

    cy.get('[data-testid="completed-tab"]').click();
    cy.url().should('include', 'tab=completed');
    cy.contains('h3', 'Add approved ICIP').should('be.visible');

    // Revert to to-do (not back to UPCOMING; that state is derived from clearance)
    cy.contains('h3', 'Add approved ICIP')
      .closest('.collaboration-area__card')
      .contains('button', 'Mark this task to do')
      .click();

    cy.get('[data-testid="toast-success"]').contains(
      'Add approved ICIP is now to-do.'
    );

    cy.contains('h3', 'Add approved ICIP').should('not.exist');
  });

  it('shows BSG Model Task in upcoming, then marks the task complete and to-do', () => {
    cy.enterModelPlanCollaborationArea('Plan with Data Exchange');

    cy.contains('button', /See all \(\d+\)/).click();

    cy.get('[data-testid="upcoming-tab"]').click();

    cy.url().should('include', 'tab=upcoming');

    cy.contains('h3', 'BSG model kick off meeting')
      .closest('.collaboration-area__card')
      .as('bsgModelCard');

    cy.get('@bsgModelCard')
      .contains('button', /View CMMI planning resources on SharePoint/i)
      .should('be.visible');

    // Mark complete: success toast, then the task moves to the Completed tab
    cy.get('@bsgModelCard')
      .contains('label', 'Mark this task complete')
      .click();

    cy.get('[data-testid="toast-success"]').contains(
      'BSG model kick off meeting is now complete.'
    );

    cy.contains('h3', 'BSG model kick off meeting').should('not.exist');

    cy.get('[data-testid="completed-tab"]').click();

    cy.url().should('include', 'tab=completed');

    cy.contains('h3', 'BSG model kick off meeting').should('be.visible');

    // Revert to to-do, back to UPCOMING tab
    cy.get('@bsgModelCard').contains('button', 'Mark this task to do').click();

    cy.get('[data-testid="toast-success"]').contains(
      'BSG model kick off meeting is now to-do.'
    );

    cy.contains('h3', 'BSG model kick off meeting').should('not.exist');

    cy.get('[data-testid="upcoming-tab"]').click();

    cy.url().should('include', 'tab=upcoming');

    cy.contains('h3', 'BSG model kick off meeting').should('be.visible');
  });

  it('shows review RREG Task in upcoming, then marks the task complete and to-do', () => {
    cy.enterModelPlanCollaborationArea('Plan with Data Exchange');

    cy.contains('button', /See all \(\d+\)/).click();

    cy.get('[data-testid="upcoming-tab"]').click();

    cy.url().should('include', 'tab=upcoming');

    cy.contains('h3', 'Review your model with RREG')
      .closest('.collaboration-area__card')
      .as('rregCard');

    cy.get('@rregCard')
      .contains('button', /View CMMI planning resources on SharePoint/i)
      .should('be.visible');

    // Mark complete: success toast, then the task moves to the Completed tab
    cy.get('@rregCard').contains('label', 'Mark this task complete').click();

    cy.get('[data-testid="toast-success"]').contains(
      'Review your model with RREG is now complete.'
    );

    cy.contains('h3', 'Review your model with RREG').should('not.exist');

    cy.get('[data-testid="completed-tab"]').click();

    cy.url().should('include', 'tab=completed');

    cy.contains('h3', 'Review your model with RREG').should('be.visible');

    // Revert to to-do, back to UPCOMING tab
    cy.get('@rregCard').contains('button', 'Mark this task to do').click();

    cy.get('[data-testid="toast-success"]').contains(
      'Review your model with RREG is now to-do.'
    );

    cy.contains('h3', 'Review your model with RREG').should('not.exist');

    cy.get('[data-testid="upcoming-tab"]').click();

    cy.url().should('include', 'tab=upcoming');

    cy.contains('h3', 'Review your model with RREG').should('be.visible');
  });

  it('shows the CR and TDL task, links out and in, then marks it complete and to-do', () => {
    const heading = 'Add your Original Medicare CRs and TDLs';

    // Search first: the plan is not on the first page of the table
    cy.get(
      '[data-testid="all-model-plans-table-wrapper"] [role="searchbox"]'
    ).type('Plan with FFS CRs and TDLs');
    cy.contains(
      '[data-testid="all-model-plans-table-wrapper"] a',
      'Plan with FFS CRs and TDLs'
    ).click();
    cy.url().should('include', '/collaboration-area');

    cy.contains('button', /See all \(\d+\)/).click();

    // A previous failed run can leave the task Completed, so revert it first
    cy.get('[data-testid="completed-tab"]').click();
    cy.url().should('include', 'tab=completed');

    cy.get('body').then($body => {
      if ($body.find(`h3:contains("${heading}")`).length > 0) {
        cy.contains('button', 'Mark this task to do').click();
        cy.contains('h3', heading).should('not.exist');
      }
    });

    cy.get('[data-testid="current-tab"]').click();

    cy.contains('h3', heading)
      .closest('.collaboration-area__card')
      .as('crtdlCard');

    cy.get('@crtdlCard').contains('FFS9001, FFS9002 + 1 more');
    cy.get('@crtdlCard').contains('TDL9001, TDL9002 + 1 more');

    // Primary action warns before leaving MINT
    cy.get('@crtdlCard')
      .contains('button', 'Add CRs or TDLs in ECHIMP')
      .click();
    cy.get('.external-link-modal').within(() => {
      cy.get('a[target="_blank"]').should('have.attr', 'href');
      cy.get('button').last().click();
    });

    // Secondary action stays in MINT
    cy.contains('a', 'View added CRs or TDLs in MINT').click();
    cy.location('pathname').should(
      'match',
      /\/models\/[^/]+\/collaboration-area\/cr-and-tdl$/
    );
    cy.contains('h4', 'FFS9001');

    cy.go('back');

    cy.contains('h3', heading)
      .closest('.collaboration-area__card')
      .contains('label', 'Mark this task complete')
      .click();

    cy.get('[data-testid="toast-success"]').contains(
      `${heading} is now complete.`
    );

    cy.get('[data-testid="completed-tab"]').click();
    cy.url().should('include', 'tab=completed');

    cy.contains('h3', heading)
      .closest('.collaboration-area__card')
      .contains('button', 'Mark this task to do')
      .click();

    cy.get('[data-testid="toast-success"]').contains(
      `${heading} is now to-do.`
    );
    cy.contains('h3', heading).should('not.exist');
  });

  it('hides the CR and TDL task for a plan without Medicare FFS', () => {
    cy.enterModelPlanCollaborationArea('Empty Plan');

    cy.contains('button', /See all \(\d+\)/).click();

    cy.get('[data-testid="tasks-page"]').should('be.visible');

    ['current', 'upcoming', 'completed'].forEach(tab => {
      cy.get(`[data-testid="${tab}-tab"]`).click();
      cy.contains('h3', 'Add your Original Medicare CRs and TDLs').should(
        'not.exist'
      );
    });
  });

  it('shows the 4i/ACO-OS task once needed and moves it to Completed', () => {
    const planName = 'Plan with IDDOC';
    const openTasks = () => {
      cy.visit('/');
      cy.get(
        '[data-testid="all-model-plans-table-wrapper"] [role="searchbox"]'
      ).type(planName);
      cy.contains(
        '[data-testid="all-model-plans-table-wrapper"] a',
        planName
      ).click();
      cy.contains('button', /See all \(\d+\)/).click();
      cy.get('[data-testid="tasks-page"]').should('be.visible');
    };

    // The seeded plan has questionnaire answers, but does not need 4i/ACO-OS
    openTasks();
    cy.contains('h3', /questionnaire for 4i or ACO-OS/).should('not.exist');

    cy.location('pathname').then(pathname => {
      cy.visit(pathname.replace(/tasks$/, 'model-plan/ops-eval-and-learning'));
    });
    cy.get('#ops-eval-and-learning-help-desk-use-true').should(
      'not.be.disabled'
    );
    cy.get('#ops-eval-and-learning-iddoc-support-true')
      .check({ force: true })
      .should('be.checked');
    cy.contains('button', 'Save and return to Model Plan').click();
    cy.location('pathname').should(
      'match',
      /\/collaboration-area\/model-plan$/
    );

    openTasks();
    cy.contains('h3', 'Start your questionnaire for 4i or ACO-OS')
      .closest('.collaboration-area__card')
      .as('iddocCard');

    // Secondary action opens the MTO in the same tab
    cy.get('@iddocCard')
      .contains('a', 'Go to MTO')
      .should('not.have.attr', 'target');
    cy.get('@iddocCard').contains('a', 'Go to MTO').click();
    cy.location('pathname').should('include', '/model-to-operations');
    cy.go('back');

    cy.contains('h3', 'Start your questionnaire for 4i or ACO-OS')
      .closest('.collaboration-area__card')
      .contains('button', 'Start')
      .click();
    cy.location('pathname').should(
      'include',
      '/iddoc-questionnaire/operations'
    );
    cy.get('#technical-contacts-identified-false')
      .should('not.be.disabled')
      .check({ force: true })
      .should('be.checked');
    cy.contains('button', 'Next').click();
    cy.location('pathname').should('include', '/iddoc-questionnaire/testing');

    openTasks();
    cy.contains('h3', 'Finalize your questionnaire for 4i or ACO-OS')
      .closest('.collaboration-area__card')
      .as('iddocCard');
    cy.get('@iddocCard').contains('Most recent edit on');
    cy.get('@iddocCard').contains('button', 'Continue').click();

    cy.location('pathname').then(pathname => {
      cy.visit(pathname.replace(/operations$/, 'monitoring'));
    });
    cy.get('#is-complete')
      .should('not.be.disabled')
      .check({ force: true })
      .should('be.checked');
    cy.contains('button', 'Save').click();
    cy.location('pathname').should('match', /\/additional-questionnaires$/);

    openTasks();
    cy.get('[data-testid="completed-tab"]').click();
    cy.contains('h3', 'Finalize your questionnaire for 4i or ACO-OS')
      .closest('.collaboration-area__card')
      .contains('button', 'Go to questionnaire');
  });
});
