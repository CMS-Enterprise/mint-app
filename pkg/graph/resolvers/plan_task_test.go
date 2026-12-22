package resolvers

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"golang.org/x/sync/errgroup"

	"github.com/cms-enterprise/mint-app/pkg/authentication"
	"github.com/cms-enterprise/mint-app/pkg/constants"
	"github.com/cms-enterprise/mint-app/pkg/email"
	"github.com/cms-enterprise/mint-app/pkg/graph/model"
	"github.com/cms-enterprise/mint-app/pkg/helpers"
	"github.com/cms-enterprise/mint-app/pkg/models"
	"github.com/cms-enterprise/mint-app/pkg/notifications"
	"github.com/cms-enterprise/mint-app/pkg/shared/oddmail"
	"github.com/cms-enterprise/mint-app/pkg/sqlutils"
	"github.com/cms-enterprise/mint-app/pkg/storage"
)

func (suite *ResolverSuite) TestPlanTaskStatusResolver() {
	r := &planTaskResolver{&Resolver{}}

	// nil object should safely default to TO_DO
	status, err := r.Status(suite.testConfigs.Context, nil)
	suite.NoError(err)
	suite.Equal(model.PlanTaskStatusToDo, status)

	// Every non-complete state should map to TO_DO status
	for _, state := range []models.PlanTaskState{
		models.PlanTaskStateNotNeeded,
		models.PlanTaskStateUpcoming,
		models.PlanTaskStateToDo,
		models.PlanTaskStateInProgress,
	} {
		task := &models.PlanTask{State: state}
		status, err = r.Status(suite.testConfigs.Context, task)
		suite.NoError(err)
		suite.Equal(model.PlanTaskStatusToDo, status, "expected state %s to map to TO_DO status", state)
	}

	// COMPLETE state should map to COMPLETE status
	taskComplete := &models.PlanTask{State: models.PlanTaskStateComplete}
	status, err = r.Status(suite.testConfigs.Context, taskComplete)
	suite.NoError(err)
	suite.Equal(model.PlanTaskStatusComplete, status)
}

func (suite *ResolverSuite) TestModelPlanTasksResolver() {
	plan := suite.createModelPlan("Plan With Tasks")

	r := &Resolver{
		store: suite.testConfigs.Store,
	}
	mpResolver := &modelPlanResolver{r}

	tasks, err := mpResolver.Tasks(suite.testConfigs.Context, plan)
	suite.NoError(err)
	suite.NotNil(tasks)
	suite.GreaterOrEqual(len(tasks), 1)

	for _, t := range tasks {
		suite.Equal(plan.ID, t.ModelPlanID)
	}
}

func (suite *ResolverSuite) TestPlanTaskMarkComplete() {
	plan := suite.createModelPlan("Plan For Manual Task Marking")

	// mark the TWO_PAGER task complete
	updated, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(updated) {
		suite.Equal(models.PlanTaskStateComplete, updated.State)
		if suite.NotNil(updated.CompletedBy) {
			suite.EqualValues(suite.testConfigs.Principal.Account().ID, *updated.CompletedBy)
		}
		suite.NotNil(updated.CompletedDts)
	}

	task := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyTwoPager)
	suite.Equal(models.PlanTaskStateComplete, task.State)

	// mark it back to TO_DO
	updated, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		false,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(updated) {
		suite.Equal(models.PlanTaskStateToDo, updated.State)
		suite.Nil(updated.CompletedBy)
		suite.Nil(updated.CompletedDts)
	}

	task = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyTwoPager)
	suite.Equal(models.PlanTaskStateToDo, task.State)
	suite.Nil(task.CompletedBy)
	suite.Nil(task.CompletedDts)
}

// TestPlanTaskMarkCompleteIsStableOnRepeat confirms that marking an already-complete task
// complete again is a true no-op - completedBy/completedDts/modifiedDts must not change - rather
// than silently rewriting them with freshly-generated values on every call. This guards
// storage.PlanTaskUpdateStateByKey's conditional-update guard, which can't compare completedDts
// directly against the newly-computed value (since that's always different) and instead has to
// check whether completion metadata is already present.
func (suite *ResolverSuite) TestPlanTaskMarkCompleteIsStableOnRepeat() {
	plan := suite.createModelPlan("Plan For Repeat Mark Complete Stability")

	first, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	suite.NotNil(first)

	time.Sleep(10 * time.Millisecond) // ensure a repeat write would produce a detectably different timestamp

	second, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(second) {
		suite.Equal(first.CompletedBy, second.CompletedBy)
		suite.Equal(first.CompletedDts, second.CompletedDts)
		suite.Equal(first.ModifiedDts, second.ModifiedDts)
	}
}

func (suite *ResolverSuite) TestPlanTaskMarkCompleteActivatesSixPager() {
	plan := suite.createModelPlan("Plan For Six Pager Activation")

	sixPagerTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeySixPager)
	suite.Equal(models.PlanTaskStateUpcoming, sixPagerTask.State)

	// marking TWO_PAGER complete activates SIX_PAGER from UPCOMING to TO_DO
	_, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	sixPagerTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeySixPager)
	suite.Equal(models.PlanTaskStateToDo, sixPagerTask.State)
	suite.Nil(sixPagerTask.CompletedBy)
	suite.Nil(sixPagerTask.CompletedDts)

	// the activation itself is attributed to the MINT system account, not the user who completed
	// TWO_PAGER, so Change History correctly shows it as an automatic change (see
	// isPlanTaskAutomaticChange in src/features/ModelPlan/ChangeHistory/util.tsx)
	if suite.NotNil(sixPagerTask.ModifiedBy) {
		suite.Equal(constants.GetSystemAccountUUID(), *sixPagerTask.ModifiedBy)
	}

	twoPagerTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyTwoPager)
	if suite.NotNil(twoPagerTask.ModifiedBy) {
		suite.Equal(suite.testConfigs.Principal.Account().ID, *twoPagerTask.ModifiedBy)
	}

	// marking TWO_PAGER back to incomplete does revert SIX_PAGER's activation
	_, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		false,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	sixPagerTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeySixPager)
	suite.Equal(models.PlanTaskStateUpcoming, sixPagerTask.State)
}

// TestPlanTaskActivationDoesNotRegressCompletedTarget confirms that re-triggering activation
// (e.g. by toggling the source task complete again) never regresses an activation target that a
// user has since completed manually. This guards the single conditional-update behavior in
// storage.PlanTaskActivateUpcoming, which only touches a target task that's still UPCOMING.
func (suite *ResolverSuite) TestPlanTaskActivationDoesNotRegressCompletedTarget() {
	plan := suite.createModelPlan("Plan For Activation Regression Guard")

	_, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	// manually complete the activated SIX_PAGER task
	_, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeySixPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	sixPagerTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeySixPager)
	suite.Equal(models.PlanTaskStateComplete, sixPagerTask.State)
	suite.NotNil(sixPagerTask.CompletedBy)
	suite.NotNil(sixPagerTask.CompletedDts)

	// toggle TWO_PAGER off and back on to re-trigger the activation cascade
	_, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		false,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	_, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	// SIX_PAGER must still be COMPLETE - activation is only ever a no-op for a non-UPCOMING target
	sixPagerTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeySixPager)
	suite.Equal(models.PlanTaskStateComplete, sixPagerTask.State)
	suite.NotNil(sixPagerTask.CompletedBy)
	suite.NotNil(sixPagerTask.CompletedDts)
}

func (suite *ResolverSuite) TestPlanTaskMarkCompleteSixPager() {
	plan := suite.createModelPlan("Plan For Six Pager Manual Task Marking")

	// SIX_PAGER starts UPCOMING and isn't activated to TO_DO until TWO_PAGER is marked complete
	_, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	sixPagerTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeySixPager)
	suite.Equal(models.PlanTaskStateToDo, sixPagerTask.State)

	// mark the SIX_PAGER task complete
	updated, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeySixPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(updated) {
		suite.Equal(models.PlanTaskStateComplete, updated.State)
		if suite.NotNil(updated.CompletedBy) {
			suite.EqualValues(suite.testConfigs.Principal.Account().ID, *updated.CompletedBy)
		}
		suite.NotNil(updated.CompletedDts)
	}

	sixPagerTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeySixPager)
	suite.Equal(models.PlanTaskStateComplete, sixPagerTask.State)

	// mark it back to TO_DO
	updated, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeySixPager,
		false,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(updated) {
		suite.Equal(models.PlanTaskStateToDo, updated.State)
		suite.Nil(updated.CompletedBy)
		suite.Nil(updated.CompletedDts)
	}

	sixPagerTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeySixPager)
	suite.Equal(models.PlanTaskStateToDo, sixPagerTask.State)
	suite.Nil(sixPagerTask.CompletedBy)
	suite.Nil(sixPagerTask.CompletedDts)
}

// TestSixPagerStatusStaysToDoThroughActivation confirms the computed status field on the
// 6-pager card stays TO_DO across the UPCOMING -> TO_DO state activation trigger, end to end
// through the resolver (not just the Status function in isolation). Status is binary
// (TO_DO/COMPLETE), so unlike state it does not distinguish UPCOMING from TO_DO.
func (suite *ResolverSuite) TestSixPagerStatusStaysToDoThroughActivation() {
	plan := suite.createModelPlan("Plan For Six Pager State Display")
	r := &planTaskResolver{&Resolver{}}

	sixPagerTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeySixPager)
	suite.Equal(models.PlanTaskStateUpcoming, sixPagerTask.State)
	status, err := r.Status(suite.testConfigs.Context, sixPagerTask)
	suite.NoError(err)
	suite.Equal(model.PlanTaskStatusToDo, status)

	_, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	sixPagerTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeySixPager)
	suite.Equal(models.PlanTaskStateToDo, sixPagerTask.State)
	status, err = r.Status(suite.testConfigs.Context, sixPagerTask)
	suite.NoError(err)
	suite.Equal(model.PlanTaskStatusToDo, status)
}

// TestPlanTaskMarkCompleteActivatesOAPresentation confirms marking SIX_PAGER complete activates
// OA_PRESENTATION from UPCOMING to TO_DO, that OA_PRESENTATION requires TWO_PAGER and SIX_PAGER to
// have both been marked complete first
func (suite *ResolverSuite) TestPlanTaskMarkCompleteActivatesOAPresentation() {
	plan := suite.createModelPlan("Plan For OA Presentation Activation")

	oaTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyOaPresentation)
	suite.Equal(models.PlanTaskStateUpcoming, oaTask.State)

	// marking TWO_PAGER complete activates SIX_PAGER, but OA_PRESENTATION remains UPCOMING until
	// SIX_PAGER itself is marked complete
	_, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	oaTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyOaPresentation)
	suite.Equal(models.PlanTaskStateUpcoming, oaTask.State)

	// marking SIX_PAGER complete activates OA_PRESENTATION from UPCOMING to TO_DO
	_, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeySixPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	oaTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyOaPresentation)
	suite.Equal(models.PlanTaskStateToDo, oaTask.State)
	suite.Nil(oaTask.CompletedBy)
	suite.Nil(oaTask.CompletedDts)

	// marking SIX_PAGER back to incomplete does not revert OA_PRESENTATION's activation (one-way)
	_, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeySixPager,
		false,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	oaTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyOaPresentation)
	suite.Equal(models.PlanTaskStateUpcoming, oaTask.State)
}

// TestPlanTaskMarkCompleteOAPresentation confirms OA_PRESENTATION can be manually marked complete
// and reverted back to Upcoming via PlanTaskMarkComplete, now that it is a manually-markable key.
func (suite *ResolverSuite) TestPlanTaskMarkCompleteOAPresentation() {
	plan := suite.createModelPlan("Plan For OA Presentation Manual Task Marking")

	// mark the OA_PRESENTATION task complete
	updated, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyOaPresentation,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(updated) {
		suite.Equal(models.PlanTaskStateComplete, updated.State)
		if suite.NotNil(updated.CompletedBy) {
			suite.EqualValues(suite.testConfigs.Principal.Account().ID, *updated.CompletedBy)
		}
		suite.NotNil(updated.CompletedDts)
		if suite.NotNil(updated.ModifiedBy) {
			suite.Equal(suite.testConfigs.Principal.Account().ID, *updated.ModifiedBy)
		}
	}

	oaTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyOaPresentation)
	suite.Equal(models.PlanTaskStateComplete, oaTask.State)

	// mark it back to Upcoming
	updated, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyOaPresentation,
		false,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(updated) {
		suite.Equal(models.PlanTaskStateUpcoming, updated.State)
		suite.Nil(updated.CompletedBy)
		suite.Nil(updated.CompletedDts)
	}

	oaTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyOaPresentation)
	suite.Equal(models.PlanTaskStateUpcoming, oaTask.State)
	suite.Nil(oaTask.CompletedBy)
	suite.Nil(oaTask.CompletedDts)
}

func (suite *ResolverSuite) TestPlanTaskMarkCompleteDraftICIP() {
	plan := suite.createModelPlan("Plan For Draft ICIP Manual Task Marking")

	// DRAFT_ICIP starts UPCOMING and isn't activated to TO_DO until SIX_PAGER is marked complete
	_, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeySixPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	draftIcipTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyDraftIcip)
	suite.Equal(models.PlanTaskStateToDo, draftIcipTask.State)

	// mark the DRAFT_ICIP task complete
	updated, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyDraftIcip,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(updated) {
		suite.Equal(models.PlanTaskStateComplete, updated.State)
		if suite.NotNil(updated.CompletedBy) {
			suite.EqualValues(suite.testConfigs.Principal.Account().ID, *updated.CompletedBy)
		}
		suite.NotNil(updated.CompletedDts)
		if suite.NotNil(updated.ModifiedBy) {
			suite.Equal(suite.testConfigs.Principal.Account().ID, *updated.ModifiedBy)
		}
	}

	draftIcipTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyDraftIcip)
	suite.Equal(models.PlanTaskStateComplete, draftIcipTask.State)

	// mark it back to TO_DO
	updated, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyDraftIcip,
		false,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(updated) {
		suite.Equal(models.PlanTaskStateToDo, updated.State)
		suite.Nil(updated.CompletedBy)
		suite.Nil(updated.CompletedDts)
	}

	draftIcipTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyDraftIcip)
	suite.Equal(models.PlanTaskStateToDo, draftIcipTask.State)
	suite.Nil(draftIcipTask.CompletedBy)
	suite.Nil(draftIcipTask.CompletedDts)
}

// TestDraftIcipStatusStaysToDoThroughActivation confirms the computed status field on the
// draft_ICIP card stays TO_DO across the UPCOMING -> TO_DO state activation trigger, end to end
// through the resolver (not just the Status function in isolation).
func (suite *ResolverSuite) TestDraftIcipStatusStaysToDoThroughActivation() {
	plan := suite.createModelPlan("Plan For Draft ICIP Status Display")
	r := &planTaskResolver{&Resolver{}}

	draftIcipTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyDraftIcip)
	suite.Equal(models.PlanTaskStateUpcoming, draftIcipTask.State)
	status, err := r.Status(suite.testConfigs.Context, draftIcipTask)
	suite.NoError(err)
	suite.Equal(model.PlanTaskStatusToDo, status)

	_, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeySixPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	draftIcipTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyDraftIcip)
	suite.Equal(models.PlanTaskStateToDo, draftIcipTask.State)
	status, err = r.Status(suite.testConfigs.Context, draftIcipTask)
	suite.NoError(err)
	suite.Equal(model.PlanTaskStatusToDo, status)
}

func (suite *ResolverSuite) TestPlanTaskMarkCompleteBSGModel() {
	plan := suite.createModelPlan("Plan For BSG Model Manual Task Marking")

	// BSG_MODEL starts UPCOMING and isn't activated to TO_DO until TWO_PAGER is marked complete
	_, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	bsgModelTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyBsgModel)
	suite.Equal(models.PlanTaskStateToDo, bsgModelTask.State)

	// mark the BSG_MODEL task complete
	updated, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyBsgModel,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(updated) {
		suite.Equal(models.PlanTaskStateComplete, updated.State)
		if suite.NotNil(updated.CompletedBy) {
			suite.EqualValues(suite.testConfigs.Principal.Account().ID, *updated.CompletedBy)
		}
		suite.NotNil(updated.CompletedDts)
		if suite.NotNil(updated.ModifiedBy) {
			suite.Equal(suite.testConfigs.Principal.Account().ID, *updated.ModifiedBy)
		}
	}

	bsgModelTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyBsgModel)
	suite.Equal(models.PlanTaskStateComplete, bsgModelTask.State)

	// mark it back to TO_DO
	updated, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyBsgModel,
		false,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(updated) {
		suite.Equal(models.PlanTaskStateToDo, updated.State)
		suite.Nil(updated.CompletedBy)
		suite.Nil(updated.CompletedDts)
	}

	bsgModelTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyBsgModel)
	suite.Equal(models.PlanTaskStateToDo, bsgModelTask.State)
	suite.Nil(bsgModelTask.CompletedBy)
	suite.Nil(bsgModelTask.CompletedDts)
}

func (suite *ResolverSuite) TestBSGModelStatusStaysToDoThroughActivation() {
	plan := suite.createModelPlan("Plan For BSG Model Status Display")
	r := &planTaskResolver{&Resolver{}}

	bsgModel := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyBsgModel)
	suite.Equal(models.PlanTaskStateUpcoming, bsgModel.State)
	status, err := r.Status(suite.testConfigs.Context, bsgModel)
	suite.NoError(err)
	suite.Equal(model.PlanTaskStatusToDo, status)

	_, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	bsgModel = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyBsgModel)
	suite.Equal(models.PlanTaskStateToDo, bsgModel.State)
	status, err = r.Status(suite.testConfigs.Context, bsgModel)
	suite.NoError(err)
	suite.Equal(model.PlanTaskStatusToDo, status)
}

func (suite *ResolverSuite) TestPlanTaskMarkCompleteReviewRREG() {
	plan := suite.createModelPlan("Plan For Review RREG Manual Task Marking")

	// REVIEW_RREG starts UPCOMING and isn't activated to TO_DO until TWO_PAGER is marked complete
	_, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	reviewRregTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyReviewRreg)
	suite.Equal(models.PlanTaskStateToDo, reviewRregTask.State)

	// mark the REVIEW_RREG task complete
	updated, err := PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyReviewRreg,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(updated) {
		suite.Equal(models.PlanTaskStateComplete, updated.State)
		if suite.NotNil(updated.CompletedBy) {
			suite.EqualValues(suite.testConfigs.Principal.Account().ID, *updated.CompletedBy)
		}
		suite.NotNil(updated.CompletedDts)
		if suite.NotNil(updated.ModifiedBy) {
			suite.Equal(suite.testConfigs.Principal.Account().ID, *updated.ModifiedBy)
		}
	}

	reviewRregTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyReviewRreg)
	suite.Equal(models.PlanTaskStateComplete, reviewRregTask.State)

	// mark it back to TO_DO
	updated, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyReviewRreg,
		false,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
	if suite.NotNil(updated) {
		suite.Equal(models.PlanTaskStateToDo, updated.State)
		suite.Nil(updated.CompletedBy)
		suite.Nil(updated.CompletedDts)
	}

	reviewRregTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyReviewRreg)
	suite.Equal(models.PlanTaskStateToDo, reviewRregTask.State)
	suite.Nil(reviewRregTask.CompletedBy)
	suite.Nil(reviewRregTask.CompletedDts)
}

func (suite *ResolverSuite) TestReviewRREGStatusStaysToDoThroughActivation() {
	plan := suite.createModelPlan("Plan For Review RREG Status Display")
	r := &planTaskResolver{&Resolver{}}

	reviewRregTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyReviewRreg)
	suite.Equal(models.PlanTaskStateUpcoming, reviewRregTask.State)
	status, err := r.Status(suite.testConfigs.Context, reviewRregTask)
	suite.NoError(err)
	suite.Equal(model.PlanTaskStatusToDo, status)

	_, err = PlanTaskMarkComplete(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyTwoPager,
		true,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	reviewRregTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyReviewRreg)
	suite.Equal(models.PlanTaskStateToDo, reviewRregTask.State)
	status, err = r.Status(suite.testConfigs.Context, reviewRregTask)
	suite.NoError(err)
	suite.Equal(model.PlanTaskStatusToDo, status)
}

func (suite *ResolverSuite) TestPlanTaskMarkCompleteRejectsCalculatedKeys() {
	plan := suite.createModelPlan("Plan For Rejected Manual Task Marking")

	for _, key := range []models.PlanTaskKey{
		models.PlanTaskKeyModelPlan,
		models.PlanTaskKeyMto,
		models.PlanTaskKeyDataExchange,
	} {
		updated, err := PlanTaskMarkComplete(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			plan.ID,
			key,
			true,
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.Error(err, "expected key %s to be rejected as not manually markable", key)
		suite.Nil(updated)

		// confirm the task was left untouched
		task := suite.getPlanTaskByKey(plan.ID, key)
		suite.Equal(models.PlanTaskStateToDo, task.State)
		suite.Nil(task.CompletedBy)
		suite.Nil(task.CompletedDts)
	}
}

func (suite *ResolverSuite) TestModelPlanCreateCreatesDefaultTasks() {
	plan := suite.createModelPlan("Plan With Default Tasks")

	tasks, err := PlanTaskGetByModelPlanIDLOADER(suite.testConfigs.Context, plan.ID)
	suite.NoError(err)
	suite.Len(tasks, len(models.DefaultPlanTasks))

	taskByKey := planTasksByKey(tasks)
	suite.NotNil(taskByKey[models.PlanTaskKeyModelPlan])
	suite.NotNil(taskByKey[models.PlanTaskKeyMto])
	suite.NotNil(taskByKey[models.PlanTaskKeyBsgModel])
	suite.NotNil(taskByKey[models.PlanTaskKeyReviewRreg])
	suite.NotNil(taskByKey[models.PlanTaskKeyDataExchange])
	suite.NotNil(taskByKey[models.PlanTaskKeyWaiverAssessmentSurvey])
	suite.NotNil(taskByKey[models.PlanTaskKeyTwoPager])
	suite.NotNil(taskByKey[models.PlanTaskKeySixPager])
	suite.NotNil(taskByKey[models.PlanTaskKeyDraftIcip])
	suite.NotNil(taskByKey[models.PlanTaskKeyCRAndTDLs])
	suite.NotNil(taskByKey[models.PlanTaskKeyOaPresentation])
	suite.NotNil(taskByKey[models.PlanTaskKeyPrepareForClearance])
	suite.NotNil(taskByKey[models.PlanTaskKeyApprovedIcip])

	upcomingKeys := map[models.PlanTaskKey]bool{
		models.PlanTaskKeyApprovedIcip:        true,
		models.PlanTaskKeyBsgModel:            true,
		models.PlanTaskKeyReviewRreg:          true,
		models.PlanTaskKeySixPager:            true,
		models.PlanTaskKeyOaPresentation:      true,
		models.PlanTaskKeyPrepareForClearance: true,
		models.PlanTaskKeyDraftIcip:           true,
	}

	for _, t := range tasks {
		suite.Equal(plan.ID, t.ModelPlanID)
		suite.Nil(t.CompletedBy)
		suite.Nil(t.CompletedDts)
		if upcomingKeys[t.Key] {
			suite.Equal(models.PlanTaskStateUpcoming, t.State)
		} else if t.Key == models.PlanTaskKeyCRAndTDLs || t.Key == models.PlanTaskKeyIddocQuestionnaire {
			suite.Equal(models.PlanTaskStateNotNeeded, t.State)
		} else {
			suite.Equal(models.PlanTaskStateToDo, t.State)
		}
	}
}

// TestApprovedIcipTaskState covers the APPROVED_ICIP task: it starts UPCOMING, becomes TO_DO from
// INTERNAL_CMMI_CLEARANCE through ENDED, and a COMPLETE task is never overwritten by the sync.
func (suite *ResolverSuite) TestApprovedIcipTaskState() {
	updateStatus := func(planID uuid.UUID, status models.ModelStatus) {
		_, err := ModelPlanUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			planID,
			map[string]interface{}{"status": status},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)
	}
	markComplete := func(planID uuid.UUID, isComplete bool) {
		_, err := PlanTaskMarkComplete(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			planID,
			models.PlanTaskKeyApprovedIcip,
			isComplete,
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)
	}
	icipState := func(planID uuid.UUID) models.PlanTaskState {
		return suite.getPlanTaskByKey(planID, models.PlanTaskKeyApprovedIcip).State
	}

	suite.Run("follows model status", func() {
		plan := suite.createModelPlan("Plan Approved ICIP Status")
		suite.Equal(models.PlanTaskStateUpcoming, icipState(plan.ID))

		updateStatus(plan.ID, models.ModelStatusIcipComplete)
		suite.Equal(models.PlanTaskStateUpcoming, icipState(plan.ID))

		for _, status := range []models.ModelStatus{
			models.ModelStatusInternalCmmiClearance,
			models.ModelStatusCmsClearance,
			models.ModelStatusHhsClearance,
			models.ModelStatusOmbAsrfClearance,
			models.ModelStatusCleared,
			models.ModelStatusAnnounced,
			models.ModelStatusActive,
			models.ModelStatusEnded,
		} {
			updateStatus(plan.ID, status)
			suite.Equal(models.PlanTaskStateToDo, icipState(plan.ID), "expected TO_DO for status %s", status)
		}

		// PAUSED / CANCELED leave the task alone
		updateStatus(plan.ID, models.ModelStatusPaused)
		suite.Equal(models.PlanTaskStateToDo, icipState(plan.ID))
		updateStatus(plan.ID, models.ModelStatusCanceled)
		suite.Equal(models.PlanTaskStateToDo, icipState(plan.ID))

		// regressing before clearance returns it to UPCOMING
		updateStatus(plan.ID, models.ModelStatusIcipComplete)
		suite.Equal(models.PlanTaskStateUpcoming, icipState(plan.ID))
	})

	suite.Run("automatic changes are attributed to the system account", func() {
		plan := suite.createModelPlan("Plan Approved ICIP Attribution")
		updateStatus(plan.ID, models.ModelStatusCmsClearance)
		suite.Equal(models.PlanTaskStateToDo, icipState(plan.ID))

		task := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyApprovedIcip)
		if suite.NotNil(task.ModifiedBy) {
			suite.Equal(constants.GetSystemAccountUUID(), *task.ModifiedBy)
		}
	})

	suite.Run("a COMPLETE task is preserved when status regresses", func() {
		plan := suite.createModelPlan("Plan With Completed Approved ICIP")
		updateStatus(plan.ID, models.ModelStatusCleared)
		markComplete(plan.ID, true)
		suite.Equal(models.PlanTaskStateComplete, icipState(plan.ID))

		updateStatus(plan.ID, models.ModelStatusPlanDraft)
		suite.Equal(models.PlanTaskStateComplete, icipState(plan.ID))
	})

	suite.Run("a task completed after the sync's read is not overwritten", func() {
		// The sync reads the task, then writes. Simulate a collaborator completing the task in that
		// window by running the sync's write (preserveComplete) against an already-COMPLETE row: the
		// write must leave it, and its completion metadata, untouched.
		plan := suite.createModelPlan("Plan Approved ICIP Concurrent Completion")
		updateStatus(plan.ID, models.ModelStatusCleared)
		markComplete(plan.ID, true)
		completed := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyApprovedIcip)
		suite.Equal(models.PlanTaskStateComplete, completed.State)
		suite.NotNil(completed.CompletedBy)
		suite.NotNil(completed.CompletedDts)

		for _, staleState := range []models.PlanTaskState{
			models.PlanTaskStateToDo,
			models.PlanTaskStateUpcoming,
		} {
			result, err := updatePlanTaskStateByKeyOpt(
				suite.testConfigs.Context,
				suite.testConfigs.Store,
				suite.testConfigs.Logger,
				plan.ID,
				models.PlanTaskKeyApprovedIcip,
				staleState,
				suite.testConfigs.Principal,
				suite.testConfigs.Principal.Account().ID,
				nil,
				email.AddressBook{},
				true,
			)
			suite.NoError(err)
			suite.Equal(models.PlanTaskStateComplete, result.State, "write of %s must not apply to a COMPLETE task", staleState)
			suite.Equal(result.PreviousState, result.State)
		}

		after := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyApprovedIcip)
		suite.Equal(models.PlanTaskStateComplete, after.State)
		suite.Equal(completed.CompletedBy, after.CompletedBy)
		suite.Equal(completed.CompletedDts, after.CompletedDts)
	})

	suite.Run("marking to do returns a completed task to TO_DO", func() {
		plan := suite.createModelPlan("Plan Approved ICIP Mark To Do")
		updateStatus(plan.ID, models.ModelStatusCleared)

		markComplete(plan.ID, true)
		suite.Equal(models.PlanTaskStateComplete, icipState(plan.ID))
		markComplete(plan.ID, false)
		suite.Equal(models.PlanTaskStateToDo, icipState(plan.ID))
	})

	suite.Run("marking to do before clearance returns a completed task to UPCOMING", func() {
		plan := suite.createModelPlan("Plan Approved ICIP Mark To Do Before Clearance")
		suite.Equal(models.PlanTaskStateUpcoming, icipState(plan.ID))

		markComplete(plan.ID, true)
		suite.Equal(models.PlanTaskStateComplete, icipState(plan.ID))
		markComplete(plan.ID, false)
		suite.Equal(models.PlanTaskStateUpcoming, icipState(plan.ID))
	})

	suite.Run("marking to do while PAUSED or CANCELED returns a completed task to UPCOMING", func() {
		for _, status := range []models.ModelStatus{models.ModelStatusPaused, models.ModelStatusCanceled} {
			plan := suite.createModelPlan("Plan Approved ICIP Unmark " + string(status))
			markComplete(plan.ID, true)
			updateStatus(plan.ID, status)
			suite.Equal(models.PlanTaskStateComplete, icipState(plan.ID))

			markComplete(plan.ID, false)
			suite.Equal(models.PlanTaskStateUpcoming, icipState(plan.ID), "expected UPCOMING for status %s", status)
		}
	})

	suite.Run("a non-collaborator can not unmark the task", func() {
		plan := suite.createModelPlan("Plan Approved ICIP Unauthorized Unmark")
		markComplete(plan.ID, true)

		notCollab := suite.getTestPrincipal(suite.testConfigs.Store, "FAIL")
		notCollab.JobCodeASSESSMENT = false // assessment users bypass the collaborator check
		_, err := PlanTaskMarkComplete(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			plan.ID,
			models.PlanTaskKeyApprovedIcip,
			false,
			notCollab,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.Error(err)
		suite.Equal(models.PlanTaskStateComplete, icipState(plan.ID))
	})

	suite.Run("marking to do waits for a concurrent status change into clearance", func() {
		// A ModelPlanUpdate into clearance locks the plan row and skips syncing the still-COMPLETE
		// task. An unmark that read the stale pre-clearance status would then write UPCOMING after
		// clearance started, so it must block on the plan row and see the new status instead.
		plan := suite.createModelPlan("Plan Approved ICIP Concurrent Clearance")
		markComplete(plan.ID, true)

		unmarkDone := make(chan struct{})
		err := sqlutils.WithTransactionNoReturn(suite.testConfigs.Store, func(tx *sqlx.Tx) error {
			existing, err := storage.ModelPlanGetByID(tx, suite.testConfigs.Logger, plan.ID)
			suite.Require().NoError(err)
			existing.Status = models.ModelStatusCmsClearance
			existing.ModifiedBy = helpers.PointerTo(suite.testConfigs.Principal.Account().ID)
			_, err = storage.ModelPlanUpdate(tx, suite.testConfigs.Logger, existing)
			suite.Require().NoError(err)

			go func() {
				defer close(unmarkDone)
				markComplete(plan.ID, false)
			}()

			select {
			case <-unmarkDone:
				suite.Fail("unmark must wait for the uncommitted status change instead of reading the stale status")
			case <-time.After(500 * time.Millisecond):
			}

			// the sync leaves the COMPLETE task alone, as ModelPlanUpdate would
			_, err = UpdatePlanTaskStateOnApprovedIcipSync(suite.testConfigs.Context, tx, suite.testConfigs.Logger, plan.ID, suite.testConfigs.Principal)
			return err
		})
		suite.NoError(err)

		select {
		case <-unmarkDone:
		case <-time.After(10 * time.Second):
			suite.FailNow("unmark did not finish after the status change committed")
		}
		suite.Equal(models.PlanTaskStateToDo, icipState(plan.ID))
	})
}

// TestPrepareForClearanceActivateIfDue exercises the actual DB-backed activation path used by
// PrepareForClearanceJob (see pkg/worker), rather than the read-time computation this used to be.
func (suite *ResolverSuite) TestPrepareForClearanceActivateIfDue() {
	activate := func(modelPlanID uuid.UUID) error {
		return PrepareForClearanceActivateIfDue(
			suite.testConfigs.Context,
			suite.testConfigs.Store,
			suite.testConfigs.Logger,
			modelPlanID,
			nil,
			email.AddressBook{},
		)
	}

	suite.Run("stays UPCOMING when clearance start date isn't set", func() {
		plan := suite.createModelPlan("Plan For Prepare For Clearance No Date")
		suite.NoError(activate(plan.ID))

		task := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyPrepareForClearance)
		suite.Equal(models.PlanTaskStateUpcoming, task.State)
	})

	suite.Run("stays UPCOMING when clearance is more than 20 days away", func() {
		plan := suite.createModelPlan("Plan For Prepare For Clearance Far Out")
		suite.setClearanceStarts(plan.ID, time.Now().AddDate(0, 0, 25))
		suite.NoError(activate(plan.ID))

		task := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyPrepareForClearance)
		suite.Equal(models.PlanTaskStateUpcoming, task.State)
	})

	suite.Run("becomes TO_DO within 20 days of clearance, attributed to the MINT system account", func() {
		plan := suite.createModelPlan("Plan For Prepare For Clearance Within Window")
		suite.setClearanceStarts(plan.ID, time.Now().AddDate(0, 0, 10))
		suite.NoError(activate(plan.ID))

		task := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyPrepareForClearance)
		suite.Equal(models.PlanTaskStateToDo, task.State)
		if suite.NotNil(task.ModifiedBy) {
			suite.Equal(constants.GetSystemAccountUUID(), *task.ModifiedBy)
		}
	})

	suite.Run("becomes TO_DO once the clearance date has passed", func() {
		plan := suite.createModelPlan("Plan For Prepare For Clearance Past Date")
		suite.setClearanceStarts(plan.ID, time.Now().AddDate(0, 0, -1))
		suite.NoError(activate(plan.ID))

		task := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyPrepareForClearance)
		suite.Equal(models.PlanTaskStateToDo, task.State)
	})

	suite.Run("is a no-op once already TO_DO", func() {
		plan := suite.createModelPlan("Plan For Prepare For Clearance Idempotent")
		suite.setClearanceStarts(plan.ID, time.Now().AddDate(0, 0, 10))
		suite.NoError(activate(plan.ID))

		first := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyPrepareForClearance)

		suite.NoError(activate(plan.ID))
		second := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyPrepareForClearance)

		suite.Equal(first.ModifiedDts, second.ModifiedDts)
	})
}

// TestPlanTaskChangeHistoryPrepareForClearance confirms PREPARE_FOR_CLEARANCE's plan_task audit
// records translate correctly - same relation/relationContent as TWO_PAGER/SIX_PAGER, and the
// actor is the acting user for a manual mark-complete vs. the MINT system account for the
// scheduled activation - which is what src/features/ModelPlan/ChangeHistory/util.tsx's
// isPlanTaskAutomaticChange relies on to distinguish "[User] marked..." from "MINT automatically
// marked...".
func (suite *ResolverSuite) TestPlanTaskChangeHistoryPrepareForClearance() {
	findPlanTaskAudit := func(planID uuid.UUID) *models.TranslatedAudit {
		audits, err := TranslatedAuditCollectionGetByModelPlanID(
			suite.testConfigs.Context,
			suite.testConfigs.Store,
			suite.testConfigs.Logger,
			suite.testConfigs.Principal,
			planID,
			nil,
			nil,
		)
		suite.NoError(err)

		for _, a := range audits {
			if a.TableName != models.TNPlanTask {
				continue
			}
			meta, ok := a.MetaData.(*models.TranslatedAuditMetaGeneric)
			if ok && meta.Relation == string(models.PlanTaskKeyPrepareForClearance) {
				return a
			}
		}
		return nil
	}

	suite.Run("calculated sync is attributed to the MINT system account", func() {
		plan := suite.createModelPlan("Plan For Prepare For Clearance Change History - Sync")
		suite.setClearanceStarts(plan.ID, time.Now().AddDate(0, 0, 10))

		basics, err := PlanBasicsGetByModelPlanIDLOADER(suite.testConfigs.Context, plan.ID)
		suite.NoError(err)
		_, err = UpdatePlanBasics(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			basics.ID,
			map[string]interface{}{
				"status": model.TaskStatusInputReadyForClearance,
			},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
		)
		suite.NoError(err)

		suite.dangerousQueueAndTranslateAllAudits()
		audit := findPlanTaskAudit(plan.ID)
		if suite.NotNil(audit, "expected a translated plan_task audit for PREPARE_FOR_CLEARANCE") {
			suite.Equal(constants.GetSystemAccountUUID(), audit.ActorID)

			meta := audit.MetaData.(*models.TranslatedAuditMetaGeneric)
			if suite.NotNil(meta.RelationContent) {
				suite.Equal(models.PlanTaskKeyPrepareForClearance.ChangeHistoryDisplayName(), *meta.RelationContent)
			}
		}
	})

	suite.Run("scheduled activation is attributed to the MINT system account", func() {
		plan := suite.createModelPlan("Plan For Prepare For Clearance Change History - Automatic")
		suite.setClearanceStarts(plan.ID, time.Now().AddDate(0, 0, 10))

		suite.NoError(PrepareForClearanceActivateIfDue(
			suite.testConfigs.Context,
			suite.testConfigs.Store,
			suite.testConfigs.Logger,
			plan.ID,
			nil,
			email.AddressBook{},
		))

		suite.dangerousQueueAndTranslateAllAudits()
		audit := findPlanTaskAudit(plan.ID)
		if suite.NotNil(audit, "expected a translated plan_task audit for PREPARE_FOR_CLEARANCE") {
			suite.Equal(constants.GetSystemAccountUUID(), audit.ActorID)
		}
	})
}

// TestPlanTaskGetModelPlanIDsDueForPrepareForClearance covers the query PrepareForClearanceBatchJob
// uses to find which model plans need activation.
func (suite *ResolverSuite) TestPlanTaskGetModelPlanIDsDueForPrepareForClearance() {
	dueSoon := suite.createModelPlan("Plan Due Soon For Clearance Batch Query")
	suite.setClearanceStarts(dueSoon.ID, time.Now().AddDate(0, 0, 10))
	suite.resetPrepareForClearanceTaskToUpcoming(dueSoon.ID)

	farOut := suite.createModelPlan("Plan Far Out For Clearance Batch Query")
	suite.setClearanceStarts(farOut.ID, time.Now().AddDate(0, 0, 25))

	noDate := suite.createModelPlan("Plan No Date For Clearance Batch Query")

	alreadyToDo := suite.createModelPlan("Plan Already To Do For Clearance Batch Query")
	suite.setClearanceStarts(alreadyToDo.ID, time.Now().AddDate(0, 0, 10))
	suite.NoError(PrepareForClearanceActivateIfDue(
		suite.testConfigs.Context,
		suite.testConfigs.Store,
		suite.testConfigs.Logger,
		alreadyToDo.ID,
		nil,
		email.AddressBook{},
	))

	triggerThreshold := time.Now().AddDate(0, 0, models.PrepareForClearanceTriggerDays)
	dueIDs, err := storage.PlanTaskGetModelPlanIDsDueForPrepareForClearance(suite.testConfigs.Store, suite.testConfigs.Logger, triggerThreshold)
	suite.NoError(err)

	dueIDSet := map[uuid.UUID]bool{}
	for _, id := range dueIDs {
		dueIDSet[*id] = true
	}

	suite.True(dueIDSet[dueSoon.ID], "expected the plan within the trigger window to be due")
	suite.False(dueIDSet[farOut.ID], "expected the plan far outside the trigger window to not be due")
	suite.False(dueIDSet[noDate.ID], "expected the plan with no clearance date to not be due")
	suite.False(dueIDSet[alreadyToDo.ID], "expected the already-TO_DO plan to not be due again")
}

// resetPrepareForClearanceTaskToUpcoming forces the task back to UPCOMING after timeline sync
// has activated it, so batch-query tests can assert the cron activation candidate set.
func (suite *ResolverSuite) resetPrepareForClearanceTaskToUpcoming(modelPlanID uuid.UUID) {
	modifiedBy := suite.testConfigs.Principal.Account().ID
	_, err := storage.PlanTaskUpdateStateByKey(
		suite.testConfigs.Store,
		suite.testConfigs.Logger,
		modelPlanID,
		models.PlanTaskKeyPrepareForClearance,
		models.PlanTaskStateUpcoming,
		nil,
		nil,
		modifiedBy,
		false,
	)
	suite.NoError(err)
}

// setClearanceStarts sets a model plan's internal clearance start date, which drives the
// PREPARE_FOR_CLEARANCE task trigger.
func (suite *ResolverSuite) setClearanceStarts(modelPlanID uuid.UUID, clearanceStarts time.Time) {
	planTimeline, err := PlanTimelineGetByModelPlanIDLOADER(suite.testConfigs.Context, modelPlanID)
	suite.NoError(err)

	changes := map[string]interface{}{
		"clearanceStarts": clearanceStarts,
	}
	_, err = UpdatePlanTimeline(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		planTimeline.ID,
		changes,
		suite.testConfigs.Principal,
		suite.testConfigs.Store,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)
}

func (suite *ResolverSuite) TestPlanTaskStateTransitions() {
	plan := suite.createModelPlan("Plan For Task Transitions")

	suite.Run("starting model plan marks MODEL_PLAN task IN_PROGRESS", func() {
		basics, err := PlanBasicsGetByModelPlanIDLOADER(suite.testConfigs.Context, plan.ID)
		suite.NoError(err)
		suite.NotNil(basics)

		changes := map[string]interface{}{
			"goal": "Updated goal to start plan",
		}
		_, err = UpdatePlanBasics(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			basics.ID,
			changes,
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
		)
		suite.NoError(err)

		task := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyModelPlan)
		suite.Equal(models.PlanTaskStateInProgress, task.State)
		suite.Nil(task.CompletedBy)
		suite.Nil(task.CompletedDts)
	})

	suite.Run("starting MTO marks only MTO task IN_PROGRESS", func() {
		_, err := MTOCategoryCreate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			"Test Category",
			plan.ID,
			nil,
		)
		suite.NoError(err)

		mtoTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyMto)
		dataExchangeTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyDataExchange)
		suite.Equal(models.PlanTaskStateInProgress, mtoTask.State)
		suite.Equal(models.PlanTaskStateToDo, dataExchangeTask.State)
	})

	suite.Run("creating common milestone marks MTO task IN_PROGRESS", func() {
		planWithMilestone := suite.createModelPlan("Plan For Common Milestone Start")
		commonMilestones, err := MTOCommonMilestoneGetByModelPlanIDLOADER(suite.testConfigs.Context, nil)
		suite.NoError(err)
		suite.NotEmpty(commonMilestones)
		commonMilestone := commonMilestones[0]

		_, err = MTOMilestoneCreateCommon(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
			planWithMilestone.ID,
			commonMilestone.ID,
			[]models.MTOCommonSolutionKey{},
		)
		suite.NoError(err)

		mtoTask := suite.getPlanTaskByKey(planWithMilestone.ID, models.PlanTaskKeyMto)
		suite.Equal(models.PlanTaskStateInProgress, mtoTask.State)
	})

	suite.Run("creating common solution marks MTO task IN_PROGRESS", func() {
		planWithSolution := suite.createModelPlan("Plan For Common Solution Start")

		_, err := MTOSolutionCreateCommon(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
			planWithSolution.ID,
			models.MTOCSKInnovation,
			[]uuid.UUID{},
		)
		suite.NoError(err)

		mtoTask := suite.getPlanTaskByKey(planWithSolution.ID, models.PlanTaskKeyMto)
		suite.Equal(models.PlanTaskStateInProgress, mtoTask.State)
	})

	suite.Run("creating standard categories marks MTO task IN_PROGRESS", func() {
		planWithStandards := suite.createModelPlan("Plan For Standard Categories Start")

		_, err := MTOCreateStandardCategories(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			planWithStandards.ID,
		)
		suite.NoError(err)

		mtoTask := suite.getPlanTaskByKey(planWithStandards.ID, models.PlanTaskKeyMto)
		suite.Equal(models.PlanTaskStateInProgress, mtoTask.State)
	})

	suite.Run("deleting last MTO data recalculates MTO task to TO_DO", func() {
		planForMTODeleteRegression := suite.createModelPlan("Plan For MTO Delete Regression")

		category, err := MTOCategoryCreate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			"Category To Delete",
			planForMTODeleteRegression.ID,
			nil,
		)
		suite.NoError(err)
		suite.NotNil(category)

		mtoTask := suite.getPlanTaskByKey(planForMTODeleteRegression.ID, models.PlanTaskKeyMto)
		suite.Equal(models.PlanTaskStateInProgress, mtoTask.State)

		err = MTOCategoryDelete(
			suite.testConfigs.Logger,
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			category.ID,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		mtoTask = suite.getPlanTaskByKey(planForMTODeleteRegression.ID, models.PlanTaskKeyMto)
		suite.Equal(models.PlanTaskStateToDo, mtoTask.State)
		suite.Nil(mtoTask.CompletedBy)
		suite.Nil(mtoTask.CompletedDts)
	})

	suite.Run("starting data exchange approach marks DATA_EXCHANGE task IN_PROGRESS", func() {
		dea, err := PlanDataExchangeApproachGetByModelPlanIDLoader(suite.testConfigs.Context, plan.ID)
		suite.NoError(err)
		suite.NotNil(dea)

		_, err = PlanDataExchangeApproachUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			dea.ID,
			map[string]interface{}{"newDataExchangeMethodsDescription": "Start data exchange approach"},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		dataExchangeTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyDataExchange)
		suite.Equal(models.PlanTaskStateInProgress, dataExchangeTask.State)
	})

	suite.Run("marking data exchange approach complete marks DATA_EXCHANGE task COMPLETE", func() {
		dea, err := PlanDataExchangeApproachGetByModelPlanIDLoader(suite.testConfigs.Context, plan.ID)
		suite.NoError(err)
		suite.NotNil(dea)

		isComplete := true
		_, err = PlanDataExchangeApproachUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			dea.ID,
			map[string]interface{}{"isDataExchangeApproachComplete": &isComplete},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		task := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyDataExchange)
		suite.Equal(models.PlanTaskStateComplete, task.State)
		if suite.NotNil(task.CompletedBy) {
			suite.Equal(suite.testConfigs.Principal.Account().ID, *task.CompletedBy)
		}
		suite.NotNil(task.CompletedDts)
	})

	suite.Run("unmarking data exchange approach complete regresses DATA_EXCHANGE to IN_PROGRESS when model is not CLEARED", func() {
		planForDEARegression := suite.createModelPlan("Plan For DEA Uncomplete Regression")

		dea, err := PlanDataExchangeApproachGetByModelPlanIDLoader(suite.testConfigs.Context, planForDEARegression.ID)
		suite.NoError(err)
		suite.NotNil(dea)

		isComplete := true
		_, err = PlanDataExchangeApproachUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			dea.ID,
			map[string]interface{}{"isDataExchangeApproachComplete": &isComplete},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		isComplete = false
		_, err = PlanDataExchangeApproachUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			dea.ID,
			map[string]interface{}{"isDataExchangeApproachComplete": &isComplete},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		task := suite.getPlanTaskByKey(planForDEARegression.ID, models.PlanTaskKeyDataExchange)
		suite.Equal(models.PlanTaskStateInProgress, task.State)
		suite.Nil(task.CompletedBy)
		suite.Nil(task.CompletedDts)
	})

	suite.Run("unmarking data exchange approach complete keeps DATA_EXCHANGE complete when model is CLEARED", func() {
		planForDEACleared := suite.createModelPlan("Plan For DEA Uncomplete While Cleared")

		dea, err := PlanDataExchangeApproachGetByModelPlanIDLoader(suite.testConfigs.Context, planForDEACleared.ID)
		suite.NoError(err)
		suite.NotNil(dea)

		isComplete := true
		_, err = PlanDataExchangeApproachUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			dea.ID,
			map[string]interface{}{"isDataExchangeApproachComplete": &isComplete},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		_, err = ModelPlanUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			planForDEACleared.ID,
			map[string]interface{}{"status": models.ModelStatusCleared},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		isComplete = false
		_, err = PlanDataExchangeApproachUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			dea.ID,
			map[string]interface{}{"isDataExchangeApproachComplete": &isComplete},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		task := suite.getPlanTaskByKey(planForDEACleared.ID, models.PlanTaskKeyDataExchange)
		suite.Equal(models.PlanTaskStateComplete, task.State)
		suite.NotNil(task.CompletedBy)
		suite.NotNil(task.CompletedDts)
	})

	suite.Run("status transitions on model plan update set appropriate tasks COMPLETE", func() {
		// When model status changes to CLEARED: MODEL_PLAN and DATA_EXCHANGE tasks COMPLETE
		_, err := ModelPlanUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			plan.ID,
			map[string]interface{}{"status": models.ModelStatusCleared},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		modelPlanTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyModelPlan)
		dataExchangeTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyDataExchange)
		suite.Equal(models.PlanTaskStateComplete, modelPlanTask.State)
		suite.NotNil(modelPlanTask.CompletedBy)
		suite.NotNil(modelPlanTask.CompletedDts)
		suite.Equal(models.PlanTaskStateComplete, dataExchangeTask.State)
		suite.NotNil(dataExchangeTask.CompletedBy)
		suite.NotNil(dataExchangeTask.CompletedDts)

		// When model status regresses from CLEARED to an earlier status:
		// MODEL_PLAN should return to IN_PROGRESS, while DATA_EXCHANGE remains COMPLETE if DEA is still COMPLETE.
		_, err = ModelPlanUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			plan.ID,
			map[string]interface{}{"status": models.ModelStatusInternalCmmiClearance},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		modelPlanTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyModelPlan)
		dataExchangeTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyDataExchange)
		suite.Equal(models.PlanTaskStateInProgress, modelPlanTask.State)
		suite.Nil(modelPlanTask.CompletedBy)
		suite.Nil(modelPlanTask.CompletedDts)
		suite.Equal(models.PlanTaskStateComplete, dataExchangeTask.State)
		suite.NotNil(dataExchangeTask.CompletedBy)
		suite.NotNil(dataExchangeTask.CompletedDts)

		// When model status changes to ACTIVE: MTO task COMPLETE
		_, err = ModelPlanUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			plan.ID,
			map[string]interface{}{"status": models.ModelStatusActive},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		mtoTask := suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyMto)
		suite.Equal(models.PlanTaskStateComplete, mtoTask.State)
		suite.NotNil(mtoTask.CompletedBy)
		suite.NotNil(mtoTask.CompletedDts)

		// When model status regresses from ACTIVE to an earlier status:
		// MTO task should return to IN_PROGRESS if MTO data exists.
		_, err = ModelPlanUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			plan.ID,
			map[string]interface{}{"status": models.ModelStatusAnnounced},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		mtoTask = suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyMto)
		suite.Equal(models.PlanTaskStateInProgress, mtoTask.State)
		suite.Nil(mtoTask.CompletedBy)
		suite.Nil(mtoTask.CompletedDts)
	})

	suite.Run("regressing from ACTIVE returns MTO to TO_DO when no MTO data exists", func() {
		planWithoutMTOData := suite.createModelPlan("Plan For Active Regression Without MTO Data")

		_, err := ModelPlanUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			planWithoutMTOData.ID,
			map[string]interface{}{"status": models.ModelStatusActive},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		_, err = ModelPlanUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			planWithoutMTOData.ID,
			map[string]interface{}{"status": models.ModelStatusAnnounced},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		mtoTask := suite.getPlanTaskByKey(planWithoutMTOData.ID, models.PlanTaskKeyMto)
		suite.Equal(models.PlanTaskStateToDo, mtoTask.State)
		suite.Nil(mtoTask.CompletedBy)
		suite.Nil(mtoTask.CompletedDts)
	})

	suite.Run("regressing from CLEARED downgrades DATA_EXCHANGE when DEA is not COMPLETE", func() {
		planForRegression := suite.createModelPlan("Plan For DEA Regression")

		_, err := ModelPlanUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			planForRegression.ID,
			map[string]interface{}{"status": models.ModelStatusCleared},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		_, err = ModelPlanUpdate(
			suite.testConfigs.Context,
			suite.testConfigs.Logger,
			planForRegression.ID,
			map[string]interface{}{"status": models.ModelStatusInternalCmmiClearance},
			suite.testConfigs.Principal,
			suite.testConfigs.Store,
			nil,
			email.AddressBook{},
		)
		suite.NoError(err)

		modelPlanTask := suite.getPlanTaskByKey(planForRegression.ID, models.PlanTaskKeyModelPlan)
		dataExchangeTask := suite.getPlanTaskByKey(planForRegression.ID, models.PlanTaskKeyDataExchange)
		suite.Equal(models.PlanTaskStateToDo, modelPlanTask.State)
		suite.Nil(modelPlanTask.CompletedBy)
		suite.Nil(modelPlanTask.CompletedDts)
		suite.Equal(models.PlanTaskStateToDo, dataExchangeTask.State)
		suite.Nil(dataExchangeTask.CompletedBy)
		suite.Nil(dataExchangeTask.CompletedDts)
	})
}

func (suite *ResolverSuite) TestPlanTaskDataLoader() {
	plan1 := suite.createModelPlan("Plan For Task Loader 1")
	plan2 := suite.createModelPlan("Plan For Task Loader 2")

	g, ctx := errgroup.WithContext(suite.testConfigs.Context)
	g.Go(func() error {
		return verifyPlanTaskLoader(ctx, plan1.ID)
	})
	g.Go(func() error {
		return verifyPlanTaskLoader(ctx, plan2.ID)
	})

	err := g.Wait()
	suite.NoError(err)
}

func verifyPlanTaskLoader(ctx context.Context, modelPlanID uuid.UUID) error {
	tasks, err := PlanTaskGetByModelPlanIDLOADER(ctx, modelPlanID)
	if err != nil {
		return err
	}

	if len(tasks) < 1 {
		return fmt.Errorf("plan task check didn't return any tasks")
	}

	for _, t := range tasks {
		if modelPlanID != t.ModelPlanID {
			return fmt.Errorf("plan task returned model plan ID %s, expected %s", t.ModelPlanID, modelPlanID)
		}
	}

	return nil
}

func (suite *ResolverSuite) getPlanTaskByKey(modelPlanID uuid.UUID, key models.PlanTaskKey) *models.PlanTask {
	tasks, err := PlanTaskGetByModelPlanIDLOADER(suite.testConfigs.Context, modelPlanID)
	suite.NoError(err)
	task := planTasksByKey(tasks)[key]
	suite.NotNil(task)
	return task
}

func planTasksByKey(tasks []*models.PlanTask) map[models.PlanTaskKey]*models.PlanTask {
	taskByKey := map[models.PlanTaskKey]*models.PlanTask{}
	for _, t := range tasks {
		taskByKey[t.Key] = t
	}
	return taskByKey
}

func (suite *ResolverSuite) TestTrySendPlanTaskNewAvailableNotificationsEmailRecipients() {
	plan := suite.createModelPlan("Plan For New Task Available Email Recipients")
	optedInCollaborator := suite.createPlanCollaborator(plan, "NTAE", []models.TeamRole{models.TeamRoleLeadership})
	optedOutCollaborator := suite.createPlanCollaborator(plan, "NTAN", []models.TeamRole{models.TeamRoleLeadership})
	optedInPrincipal := suite.getTestPrincipal(suite.testConfigs.Store, "NTAE")

	_, err := UserNotificationPreferencesUpdate(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		optedInPrincipal,
		suite.testConfigs.Store,
		map[string]interface{}{
			"newTaskAdded": models.UserNotificationPreferenceFlags{models.UserNotificationPreferenceEmail},
		},
	)
	suite.NoError(err)

	mockController := gomock.NewController(suite.T())
	defer mockController.Finish()
	mockEmailService := oddmail.NewMockEmailService(mockController)
	mockEmailService.EXPECT().GetConfig().Return(&oddmail.GoSimpleMailServiceConfig{
		ClientAddress: "http://localhost:3005",
	}).AnyTimes()

	type sentEmail struct {
		body string
		bcc  []string
	}
	var (
		mu         sync.Mutex
		wg         sync.WaitGroup
		sentEmails []sentEmail
	)
	wg.Add(2)
	mockEmailService.EXPECT().
		Send(
			gomock.Eq("unit-test-execution@mint.cms.gov"),
			gomock.Nil(),
			gomock.Nil(),
			gomock.Any(),
			gomock.Eq("text/html"),
			gomock.Any(),
			gomock.Any(),
		).
		DoAndReturn(func(_ string, _, _ *string, _, _ string, body string, opts ...oddmail.EmailOption) error {
			var emailOptions oddmail.EmailOptions
			for _, opt := range opts {
				opt(&emailOptions)
			}

			mu.Lock()
			sentEmails = append(sentEmails, sentEmail{
				body: body,
				bcc:  emailOptions.BccAddresses,
			})
			mu.Unlock()
			wg.Done()
			return nil
		}).
		Times(2)

	inAppBefore := suite.numUnreadNotifications(suite.testConfigs.Principal)
	trySendPlanTaskNewAvailableEmails(
		suite.testConfigs.Context,
		suite.testConfigs.Store,
		suite.testConfigs.Logger,
		plan.ID,
		suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyModelPlan),
		suite.testConfigs.Principal.Account().ID,
		mockEmailService,
		email.AddressBook{DefaultSender: "unit-test-execution@mint.cms.gov"},
	)
	suite.Equal(inAppBefore, suite.numUnreadNotifications(suite.testConfigs.Principal))

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		suite.FailNow("timed out waiting for new task available emails to send")
	}

	suite.Len(sentEmails, 2)

	leadEmail := suite.testConfigs.Principal.Account().Email
	nonLeadEmail, err := optedInCollaborator.UserAccount(suite.testConfigs.Context)
	suite.NoError(err)
	optedOutEmail, err := optedOutCollaborator.UserAccount(suite.testConfigs.Context)
	suite.NoError(err)

	for _, sent := range sentEmails {
		if strings.Contains(sent.body, "listed as the Model Lead") {
			suite.ElementsMatch([]string{leadEmail}, sent.bcc)
		} else {
			suite.ElementsMatch([]string{nonLeadEmail.Email}, sent.bcc)
			suite.NotContains(sent.bcc, optedOutEmail.Email)
		}
	}
}

func (suite *ResolverSuite) TestUpdatePlanTaskStateToDoSendsNewAvailableInAppNotification() {
	plan := suite.createModelPlan("Plan For New Task Available In-App")
	suite.createPlanCollaborator(plan, "NTAI", []models.TeamRole{models.TeamRoleLeadership})
	suite.createPlanCollaborator(plan, "NTAX", []models.TeamRole{models.TeamRoleLeadership})
	optedInPrincipal := suite.getTestPrincipal(suite.testConfigs.Store, "NTAI")
	optedOutPrincipal := suite.getTestPrincipal(suite.testConfigs.Store, "NTAX")

	_, err := UserNotificationPreferencesUpdate(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		optedInPrincipal,
		suite.testConfigs.Store,
		map[string]interface{}{
			"newTaskAdded": models.UserNotificationPreferenceFlags{models.UserNotificationPreferenceInApp},
		},
	)
	suite.NoError(err)

	_, err = updatePlanTaskStateByKey(
		suite.testConfigs.Context,
		suite.testConfigs.Store,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyModelPlan,
		models.PlanTaskStateComplete,
		suite.testConfigs.Principal,
		suite.testConfigs.Principal.Account().ID,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	leadBefore := suite.numUnreadNotifications(suite.testConfigs.Principal)
	optedInBefore := suite.numUnreadNotifications(optedInPrincipal)
	optedOutBefore := suite.numUnreadNotifications(optedOutPrincipal)

	_, err = updatePlanTaskStateByKey(
		suite.testConfigs.Context,
		suite.testConfigs.Store,
		suite.testConfigs.Logger,
		plan.ID,
		models.PlanTaskKeyModelPlan,
		models.PlanTaskStateToDo,
		suite.testConfigs.Principal,
		suite.testConfigs.Principal.Account().ID,
		nil,
		email.AddressBook{},
	)
	suite.NoError(err)

	suite.Equal(leadBefore+1, suite.numUnreadNotifications(suite.testConfigs.Principal))
	suite.Equal(optedInBefore+1, suite.numUnreadNotifications(optedInPrincipal))
	suite.Equal(optedOutBefore, suite.numUnreadNotifications(optedOutPrincipal))
}

func (suite *ResolverSuite) TestTrySendPlanTaskCompletedNotificationsEmailRecipients() {
	plan := suite.createModelPlan("Plan For Task Completed Email Recipients")
	optedInCollaborator := suite.createPlanCollaborator(plan, "TCEM", []models.TeamRole{models.TeamRoleLeadership})
	optedOutCollaborator := suite.createPlanCollaborator(plan, "TCNO", []models.TeamRole{models.TeamRoleLeadership})
	optedInPrincipal := suite.getTestPrincipal(suite.testConfigs.Store, "TCEM")

	_, err := UserNotificationPreferencesUpdate(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		optedInPrincipal,
		suite.testConfigs.Store,
		map[string]interface{}{
			"taskCompleted": models.UserNotificationPreferenceFlags{models.UserNotificationPreferenceEmail},
		},
	)
	suite.NoError(err)

	mockController := gomock.NewController(suite.T())
	defer mockController.Finish()
	mockEmailService := oddmail.NewMockEmailService(mockController)
	mockEmailService.EXPECT().GetConfig().Return(&oddmail.GoSimpleMailServiceConfig{
		ClientAddress: "http://localhost:3005",
	}).AnyTimes()

	type sentEmail struct {
		body string
		bcc  []string
	}
	var (
		mu         sync.Mutex
		wg         sync.WaitGroup
		sentEmails []sentEmail
	)
	wg.Add(2)
	mockEmailService.EXPECT().
		Send(
			gomock.Eq("unit-test-execution@mint.cms.gov"),
			gomock.Nil(),
			gomock.Nil(),
			gomock.Any(),
			gomock.Eq("text/html"),
			gomock.Any(),
			gomock.Any(),
		).
		DoAndReturn(func(_ string, _, _ *string, _, _ string, body string, opts ...oddmail.EmailOption) error {
			var emailOptions oddmail.EmailOptions
			for _, opt := range opts {
				opt(&emailOptions)
			}

			mu.Lock()
			sentEmails = append(sentEmails, sentEmail{
				body: body,
				bcc:  emailOptions.BccAddresses,
			})
			mu.Unlock()
			wg.Done()
			return nil
		}).
		Times(2)

	inAppBefore := suite.numUnreadNotifications(suite.testConfigs.Principal)
	trySendPlanTaskCompletedEmails(
		suite.testConfigs.Context,
		suite.testConfigs.Store,
		suite.testConfigs.Logger,
		plan.ID,
		suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyModelPlan),
		suite.testConfigs.Principal,
		mockEmailService,
		email.AddressBook{DefaultSender: "unit-test-execution@mint.cms.gov"},
	)
	suite.Equal(inAppBefore, suite.numUnreadNotifications(suite.testConfigs.Principal))

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		suite.FailNow("timed out waiting for task completed emails to send")
	}

	suite.Len(sentEmails, 2)

	leadEmail := suite.testConfigs.Principal.Account().Email
	nonLeadEmail, err := optedInCollaborator.UserAccount(suite.testConfigs.Context)
	suite.NoError(err)
	optedOutEmail, err := optedOutCollaborator.UserAccount(suite.testConfigs.Context)
	suite.NoError(err)

	for _, sent := range sentEmails {
		if strings.Contains(sent.body, "listed as the Model Lead") {
			suite.ElementsMatch([]string{leadEmail}, sent.bcc)
		} else {
			suite.ElementsMatch([]string{nonLeadEmail.Email}, sent.bcc)
			suite.NotContains(sent.bcc, optedOutEmail.Email)
		}
	}
}

func (suite *ResolverSuite) TestTrySendPlanTaskCompletedNotificationsInAppRecipients() {
	plan := suite.createModelPlan("Plan For Task Completed In-App Recipients")
	suite.createPlanCollaborator(plan, "TCIA", []models.TeamRole{models.TeamRoleLeadership})
	suite.createPlanCollaborator(plan, "TCIX", []models.TeamRole{models.TeamRoleLeadership})
	optedInPrincipal := suite.getTestPrincipal(suite.testConfigs.Store, "TCIA")
	optedOutPrincipal := suite.getTestPrincipal(suite.testConfigs.Store, "TCIX")

	_, err := UserNotificationPreferencesUpdate(
		suite.testConfigs.Context,
		suite.testConfigs.Logger,
		optedInPrincipal,
		suite.testConfigs.Store,
		map[string]interface{}{
			"taskCompleted": models.UserNotificationPreferenceFlags{models.UserNotificationPreferenceInApp},
		},
	)
	suite.NoError(err)

	leadBefore := suite.numUnreadNotifications(suite.testConfigs.Principal)
	optedInBefore := suite.numUnreadNotifications(optedInPrincipal)
	optedOutBefore := suite.numUnreadNotifications(optedOutPrincipal)

	trySendPlanTaskCompletedNotifications(
		suite.testConfigs.Context,
		suite.testConfigs.Store,
		suite.testConfigs.Logger,
		plan.ID,
		suite.getPlanTaskByKey(plan.ID, models.PlanTaskKeyModelPlan),
		suite.testConfigs.Principal,
		nil,
		email.AddressBook{},
	)

	suite.Equal(leadBefore+1, suite.numUnreadNotifications(suite.testConfigs.Principal))
	suite.Equal(optedInBefore+1, suite.numUnreadNotifications(optedInPrincipal))
	suite.Equal(optedOutBefore, suite.numUnreadNotifications(optedOutPrincipal))
}

func (suite *ResolverSuite) numUnreadNotifications(principal *authentication.ApplicationPrincipal) int {
	userNotifications, err := notifications.UserNotificationCollectionGetByUser(
		suite.testConfigs.Context,
		suite.testConfigs.Store,
		principal,
	)
	suite.NoError(err)
	return userNotifications.NumUnreadNotifications()
}

func (suite *ResolverSuite) TestPlanTaskCompletedByUserAccountResolver() {
	// When CompletedBy is not set, the embedded completedByRelation method (auto-bound by
	// gqlgen, see plan_task.graphql) should return nil without error
	task := models.NewPlanTask(
		uuid.New(),
		uuid.New(),
		models.PlanTaskKeyModelPlan,
		models.PlanTaskStateToDo,
	)

	account, err := task.CompletedByUserAccount(suite.testConfigs.Context)
	suite.NoError(err)
	suite.Nil(account)
}
