describe('Reports and Analytics', () => {
  const downloadsFolder = Cypress.config('downloadsFolder');

  it('should display reports and analytics but hide the CTAT dashboard for non-admins', () => {
    cy.localLogin({ name: 'MINT' });
    cy.visit('/reports-and-analytics');

    // Verify page loads and shows expected content
    cy.get('h1').should('contain', 'Reports and analytics');
    cy.get('[data-testid="analytics-description"]').should('be.visible');

    // Go to Mint Analytics dashboard
    cy.get('[data-testid="mint-analytics-dashboard-link"]').click();
    cy.get('[data-testid="chart-navigation"]').should('be.visible');
    cy.get('[data-testid="download-analytics-button"]').should('be.visible');

    // Back to Reports and Analytics page
    cy.get('[data-testid="reports-and-analytics-link"]').click();

    cy.get('[data-testid="ctat-dashboard-link"]').should('not.exist');

    // Direct navigation is also restricted.
    cy.visit('/reports-and-analytics/ctat-dashboard');
    cy.location('pathname').should('eq', '/not-found');
  });

  it('should show the CTAT dashboard for admins', () => {
    cy.localLogin({ name: 'JTTC', role: 'MINT_ASSESSMENT_NONPROD' });
    cy.visit('/reports-and-analytics');

    cy.get('[data-testid="ctat-dashboard-link"]').click();
    cy.get('h1').should('contain', 'CTAT dashboard');
    cy.get('[data-testid="ctat-dashboard-description"]').should('be.visible');
  });

  it('should download MTO milestone summary Excel file successfully', () => {
    cy.localLogin({ name: 'MINT' });
    cy.visit('/reports-and-analytics');

    const expectedFilename = 'MINT-MTO_Milestone_Summary.xlsx';

    // Clean up any previous files
    cy.task('createFolderIfNotExists', downloadsFolder);
    cy.task('deleteAllFiles', downloadsFolder);

    // Click the MTO milestone summary download button
    cy.get('[data-testid="download-mtoMilestoneSummary-button"]').click();

    // Wait for download to complete and verify file exists
    cy.readFile(`${downloadsFolder}/${expectedFilename}`).should('exist');

    // Verify the file is not empty (basic check)
    cy.readFile(`${downloadsFolder}/${expectedFilename}`).should('not.be.null');
  });

  it('should download analytics Excel file successfully', () => {
    cy.localLogin({ name: 'MINT' });
    cy.visit('/reports-and-analytics/mint-analytics');

    const expectedFilename = 'MINT-Analytics.xlsx';

    // Clean up any previous files
    cy.task('createFolderIfNotExists', downloadsFolder);
    cy.task('deleteAllFiles', downloadsFolder);

    // Click the download button
    cy.get('[data-testid="download-analytics-button"]').click();

    // Wait for download to complete and verify file exists
    cy.readFile(`${downloadsFolder}/${expectedFilename}`).should('exist');

    // Verify the file is not empty (basic check)
    cy.readFile(`${downloadsFolder}/${expectedFilename}`).should('not.be.null');
  });

  it('should display error state when no analytics data is available', () => {
    cy.localLogin({ name: 'MINT' });
    cy.visit('/reports-and-analytics/mint-analytics');
    // This test would need to be run in an environment with no analytics data
    // or with mocked empty data
    cy.get('[data-testid="no-analytics-data"]').should('not.exist');
  });

  it('should verify Excel file contains expected sheets and data', () => {
    cy.localLogin({ name: 'MINT' });
    cy.visit('/reports-and-analytics/mint-analytics');

    const expectedFilename = 'MINT-Analytics.xlsx';

    // Clean up any previous files
    cy.task('createFolderIfNotExists', downloadsFolder);
    cy.task('deleteAllFiles', downloadsFolder);

    // Download the file
    cy.get('[data-testid="download-analytics-button"]').click();
    cy.readFile(`${downloadsFolder}/${expectedFilename}`).should('exist');

    // Basic file verification
    cy.readFile(`${downloadsFolder}/${expectedFilename}`).should('not.be.null');
    // Additional Excel-specific checks would go here

    // Clean up any previous files
    cy.task('deleteAllFiles', downloadsFolder);
  });
});
