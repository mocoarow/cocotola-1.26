package study_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	questionapi "github.com/mocoarow/cocotola-1.26/cocotola-question/api"
	"github.com/mocoarow/cocotola-1.26/cocotola-question/domain"
	studyservice "github.com/mocoarow/cocotola-1.26/cocotola-question/service/study"
)

func Test_GetStudySummaryHandler_shouldReturn200_whenValidRequest(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	summaryUsecase := NewMockGetStudySummaryUsecase(t)
	output := &studyservice.GetStudySummaryOutput{
		NewCount:               5,
		ReviewCount:            12,
		TotalDue:               17,
		ReviewRatioNumerator:   9,
		ReviewRatioDenominator: 10,
	}
	summaryUsecase.On("GetStudySummary", mock.Anything, mock.Anything).Return(output, nil).Once()

	r := initStudyRouterWithSummary(ctx, t, summaryUsecase)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/workbook/"+fixtureWorkbookID+"/study/summary", nil)
	require.NoError(t, err)
	r.ServeHTTP(w, req)
	respBytes := readBytes(t, w.Body)

	// then
	assert.Equal(t, http.StatusOK, w.Code)

	var resp questionapi.StudySummaryResponse
	decodeJSON(t, respBytes, &resp)
	assert.EqualValues(t, 5, resp.NewCount)
	assert.EqualValues(t, 12, resp.ReviewCount)
	assert.EqualValues(t, 17, resp.TotalDue)
	assert.EqualValues(t, 9, resp.ReviewRatioNumerator)
	assert.EqualValues(t, 10, resp.ReviewRatioDenominator)
}

func Test_GetStudySummaryHandler_shouldReturn400_whenPracticeIsNotBoolean(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	summaryUsecase := NewMockGetStudySummaryUsecase(t)
	r := initStudyRouterWithSummary(ctx, t, summaryUsecase)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/workbook/"+fixtureWorkbookID+"/study/summary?practice=maybe", nil)
	require.NoError(t, err)
	r.ServeHTTP(w, req)
	respBytes := readBytes(t, w.Body)

	// then
	assert.Equal(t, http.StatusBadRequest, w.Code)
	validateErrorResponse(t, respBytes, "invalid_request", "practice must be a boolean")
}

func Test_GetStudySummaryHandler_shouldReturn403_whenForbidden(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	summaryUsecase := NewMockGetStudySummaryUsecase(t)
	summaryUsecase.On("GetStudySummary", mock.Anything, mock.Anything).Return(nil, fmt.Errorf("get study summary: %w", domain.ErrForbidden)).Once()

	r := initStudyRouterWithSummary(ctx, t, summaryUsecase)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/workbook/"+fixtureWorkbookID+"/study/summary", nil)
	require.NoError(t, err)
	r.ServeHTTP(w, req)
	respBytes := readBytes(t, w.Body)

	// then
	assert.Equal(t, http.StatusForbidden, w.Code)
	validateErrorResponse(t, respBytes, "forbidden", "Forbidden")
}

func Test_GetStudySummaryHandler_shouldReturn404_whenWorkbookNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	// given
	summaryUsecase := NewMockGetStudySummaryUsecase(t)
	summaryUsecase.On("GetStudySummary", mock.Anything, mock.Anything).Return(nil, fmt.Errorf("find workbook: %w", domain.ErrWorkbookNotFound)).Once()

	r := initStudyRouterWithSummary(ctx, t, summaryUsecase)
	w := httptest.NewRecorder()

	// when
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "/api/v1/workbook/"+fixtureWorkbookID+"/study/summary", nil)
	require.NoError(t, err)
	r.ServeHTTP(w, req)
	respBytes := readBytes(t, w.Body)

	// then
	assert.Equal(t, http.StatusNotFound, w.Code)
	validateErrorResponse(t, respBytes, "workbook_not_found", "workbook not found")
}
