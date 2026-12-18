package study_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	libhandler "github.com/mocoarow/cocotola-1.26/cocotola-lib/controller/handler"

	questionapi "github.com/mocoarow/cocotola-1.26/cocotola-question/api"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/controller"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/controller/handler"
	studyhandler "github.com/mocoarow/cocotola-1.26/cocotola-question/controller/handler/study"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
)

const (
	fixtureUserID         = "user-1"
	fixtureOrganizationID = "org-1"
	fixtureWorkbookID     = "wb-1"
	fixtureQuestionID     = "q-1"
)

func fakeAuthMiddleware(userID string, organizationName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(controller.ContextFieldUserID{}, userID)
		c.Set(controller.ContextFieldOrganizationName{}, organizationName)
		c.Next()
	}
}

func fakeOrgResolverMiddleware(orgID string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set(controller.ContextFieldOrganizationID{}, orgID)
		c.Next()
	}
}

func noopMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}

func initStudyRouter(ctx context.Context, t *testing.T, getUsecase *MockGetStudyQuestionsUsecase, recordUsecase *MockRecordAnswerUsecase) *gin.Engine {
	t.Helper()
	return initStudyRouterWithMiddleware(ctx, t, getUsecase, NewMockGetStudySummaryUsecase(t), recordUsecase, NewMockDeleteStudyHistoryUsecase(t), NewMockListStudyRecordsUsecase(t), fakeAuthMiddleware(fixtureUserID, "org1"), fakeOrgResolverMiddleware(fixtureOrganizationID))
}

func initStudyRouterWithSummary(ctx context.Context, t *testing.T, summaryUsecase *MockGetStudySummaryUsecase) *gin.Engine {
	t.Helper()
	return initStudyRouterWithMiddleware(ctx, t, NewMockGetStudyQuestionsUsecase(t), summaryUsecase, NewMockRecordAnswerUsecase(t), NewMockDeleteStudyHistoryUsecase(t), NewMockListStudyRecordsUsecase(t), fakeAuthMiddleware(fixtureUserID, "org1"), fakeOrgResolverMiddleware(fixtureOrganizationID))
}

func initStudyRouterWithDelete(ctx context.Context, t *testing.T, deleteUsecase *MockDeleteStudyHistoryUsecase) *gin.Engine {
	t.Helper()
	return initStudyRouterWithMiddleware(ctx, t, NewMockGetStudyQuestionsUsecase(t), NewMockGetStudySummaryUsecase(t), NewMockRecordAnswerUsecase(t), deleteUsecase, NewMockListStudyRecordsUsecase(t), fakeAuthMiddleware(fixtureUserID, "org1"), fakeOrgResolverMiddleware(fixtureOrganizationID))
}

func initStudyRouterWithListRecords(ctx context.Context, t *testing.T, listUsecase *MockListStudyRecordsUsecase) *gin.Engine {
	t.Helper()
	return initStudyRouterWithMiddleware(ctx, t, NewMockGetStudyQuestionsUsecase(t), NewMockGetStudySummaryUsecase(t), NewMockRecordAnswerUsecase(t), NewMockDeleteStudyHistoryUsecase(t), listUsecase, fakeAuthMiddleware(fixtureUserID, "org1"), fakeOrgResolverMiddleware(fixtureOrganizationID))
}

func initStudyRouterWithMiddleware(ctx context.Context, t *testing.T, getUsecase *MockGetStudyQuestionsUsecase, summaryUsecase *MockGetStudySummaryUsecase, recordUsecase *MockRecordAnswerUsecase, deleteUsecase *MockDeleteStudyHistoryUsecase, listUsecase *MockListStudyRecordsUsecase, authMiddleware gin.HandlerFunc, orgMiddleware gin.HandlerFunc) *gin.Engine {
	t.Helper()

	router, err := libhandler.InitRootRouterGroup(ctx, serverConfig, domain.AppName)
	require.NoError(t, err)
	api := router.Group("api")
	v1 := api.Group("v1")

	getStudyQuestionsHandler := studyhandler.NewGetStudyQuestionsHandler(getUsecase, handler.NewAudioURLBuilder(""))
	getStudySummaryHandler := studyhandler.NewGetStudySummaryHandler(summaryUsecase)
	recordAnswerHandler := studyhandler.NewRecordAnswerHandler(recordUsecase)
	deleteStudyHistoryHandler := studyhandler.NewDeleteStudyHistoryHandler(deleteUsecase)
	listStudyRecordsHandler := studyhandler.NewListStudyRecordsHandler(listUsecase)
	studyhandler.InitStudyRouter(getStudyQuestionsHandler, getStudySummaryHandler, recordAnswerHandler, deleteStudyHistoryHandler, listStudyRecordsHandler, v1, authMiddleware, orgMiddleware)

	return router
}

func initDashboardRouter(ctx context.Context, t *testing.T, dashboardUsecase *MockGetDashboardUsecase, authMiddleware gin.HandlerFunc, orgMiddleware gin.HandlerFunc) *gin.Engine {
	t.Helper()

	router, err := libhandler.InitRootRouterGroup(ctx, serverConfig, domain.AppName)
	require.NoError(t, err)
	api := router.Group("api")
	v1 := api.Group("v1")

	getDashboardHandler := studyhandler.NewGetDashboardHandler(dashboardUsecase)
	studyhandler.InitDashboardRouter(getDashboardHandler, v1, authMiddleware, orgMiddleware)

	return router
}

func readBytes(t *testing.T, b *bytes.Buffer) []byte {
	t.Helper()
	respBytes, err := io.ReadAll(b)
	require.NoError(t, err)
	return respBytes
}

func decodeJSON(t *testing.T, data []byte, v any) {
	t.Helper()
	require.NoError(t, json.Unmarshal(data, v))
}

func validateErrorResponse(t *testing.T, respBytes []byte, expectedErrorCode string, expectedErrorMessage string) {
	t.Helper()

	var resp questionapi.ErrorResponse
	decodeJSON(t, respBytes, &resp)

	assert.Equal(t, expectedErrorCode, resp.Code)
	assert.Equal(t, expectedErrorMessage, resp.Message)
}
