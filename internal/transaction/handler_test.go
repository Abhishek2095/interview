package transaction_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/Abhishek2095/interview/internal/platform/apperr"
	"github.com/Abhishek2095/interview/internal/platform/model"
	"github.com/Abhishek2095/interview/internal/transaction"
	"github.com/Abhishek2095/interview/internal/transaction/txnmock"
	"github.com/Abhishek2095/interview/pkg/logger/loggermock"
)

func TestHandlerCreate(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		mockSetup  func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - returns 201",
			body: `{"group_id":"group-1","user_id":"user-1","amount":10000,"split_way":"equal","splits":[{"user_id":"user-1","amount":5000},{"user_id":"user-2","amount":5000}]}`,
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().Create(mock.Anything, mock.Anything).Return(&transaction.Transaction{
					BaseModel: model.BaseModel{ID: "txn-1"},
					GroupID:   "group-1",
					UserID:    "user-1",
					Amount:    10000,
					SplitWay:  transaction.SplitEqual,
				}, nil)
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "bad JSON - returns 400",
			body: `{invalid json`,
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "service validation error - returns 422",
			body: `{"group_id":"group-1","user_id":"user-1","amount":-100,"split_way":"equal"}`,
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().Create(mock.Anything, mock.Anything).
					Return(nil, apperr.NewValidation("amount must be positive"))
			},
			wantStatus: http.StatusUnprocessableEntity,
		},
		{
			name: "service not found error - returns 404",
			body: `{"group_id":"group-1","user_id":"user-1","amount":10000,"split_way":"equal"}`,
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().Create(mock.Anything, mock.Anything).
					Return(nil, apperr.NewNotFound("group"))
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "service internal error - returns 500",
			body: `{"group_id":"group-1","user_id":"user-1","amount":10000,"split_way":"equal"}`,
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().Create(mock.Anything, mock.Anything).
					Return(nil, errors.New("db connection failed"))
				log.EXPECT().Error(mock.Anything, mock.Anything, mock.Anything).Return()
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := txnmock.NewMockTransactionService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			handler := transaction.NewHandler(mockSvc, mockLog)
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBufferString(tt.body))

			handler.Create(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusCreated {
				var resp transaction.Transaction
				err := json.NewDecoder(w.Body).Decode(&resp)
				require.NoError(t, err)
				assert.Equal(t, "txn-1", resp.ID)
			}
		})
	}
}

func TestHandlerList(t *testing.T) {
	tests := []struct {
		name       string
		mockSetup  func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger)
		wantStatus int
		wantCount  int
	}{
		{
			name: "success - returns 200",
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().List(mock.Anything).Return([]transaction.Transaction{
					{BaseModel: model.BaseModel{ID: "txn-1"}, Amount: 10000},
					{BaseModel: model.BaseModel{ID: "txn-2"}, Amount: 20000},
				}, nil)
			},
			wantStatus: http.StatusOK,
			wantCount:  2,
		},
		{
			name: "service error - returns 500",
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().List(mock.Anything).Return(nil, errors.New("db error"))
				log.EXPECT().Error(mock.Anything, mock.Anything, mock.Anything).Return()
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := txnmock.NewMockTransactionService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			handler := transaction.NewHandler(mockSvc, mockLog)
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/transactions", nil)

			handler.List(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusOK {
				var resp []transaction.Transaction
				err := json.NewDecoder(w.Body).Decode(&resp)
				require.NoError(t, err)
				assert.Len(t, resp, tt.wantCount)
			}
		})
	}
}

func TestHandlerGet(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		mockSetup  func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - returns 200",
			id:   "txn-1",
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().GetByID(mock.Anything, "txn-1").Return(&transaction.Transaction{
					BaseModel: model.BaseModel{ID: "txn-1"},
					GroupID:   "group-1",
					Amount:    10000,
				}, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "not found - returns 404",
			id:   "nonexistent",
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().GetByID(mock.Anything, "nonexistent").
					Return(nil, apperr.NewNotFound("transaction"))
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "internal error - returns 500",
			id:   "txn-1",
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().GetByID(mock.Anything, "txn-1").
					Return(nil, errors.New("db error"))
				log.EXPECT().Error(mock.Anything, mock.Anything, mock.Anything).Return()
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := txnmock.NewMockTransactionService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			handler := transaction.NewHandler(mockSvc, mockLog)
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodGet, "/transactions/"+tt.id, nil)
			r.SetPathValue("id", tt.id)

			handler.Get(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusOK {
				var resp transaction.Transaction
				err := json.NewDecoder(w.Body).Decode(&resp)
				require.NoError(t, err)
				assert.Equal(t, "txn-1", resp.ID)
			}
		})
	}
}

func TestHandlerUpdate(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		body       string
		mockSetup  func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - returns 200",
			id:   "txn-1",
			body: `{"group_id":"group-1","user_id":"user-1","amount":20000,"split_way":"specific"}`,
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().Update(mock.Anything, "txn-1", mock.Anything).Return(&transaction.Transaction{
					BaseModel: model.BaseModel{ID: "txn-1"},
					GroupID:   "group-1",
					UserID:    "user-1",
					Amount:    20000,
					SplitWay:  transaction.SplitSpecific,
				}, nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "bad JSON - returns 400",
			id:   "txn-1",
			body: `{invalid}`,
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "not found - returns 404",
			id:   "nonexistent",
			body: `{"group_id":"group-1","amount":20000}`,
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().Update(mock.Anything, "nonexistent", mock.Anything).
					Return(nil, apperr.NewNotFound("transaction"))
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "internal error - returns 500",
			id:   "txn-1",
			body: `{"group_id":"group-1","amount":20000}`,
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().Update(mock.Anything, "txn-1", mock.Anything).
					Return(nil, errors.New("db error"))
				log.EXPECT().Error(mock.Anything, mock.Anything, mock.Anything).Return()
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := txnmock.NewMockTransactionService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			handler := transaction.NewHandler(mockSvc, mockLog)
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodPut, "/transactions/"+tt.id, bytes.NewBufferString(tt.body))
			r.SetPathValue("id", tt.id)

			handler.Update(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusOK {
				var resp transaction.Transaction
				err := json.NewDecoder(w.Body).Decode(&resp)
				require.NoError(t, err)
				assert.Equal(t, "txn-1", resp.ID)
				assert.Equal(t, int64(20000), resp.Amount)
			}
		})
	}
}

func TestHandlerDelete(t *testing.T) {
	tests := []struct {
		name       string
		id         string
		mockSetup  func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger)
		wantStatus int
	}{
		{
			name: "success - returns 200",
			id:   "txn-1",
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().Delete(mock.Anything, "txn-1").Return(nil)
			},
			wantStatus: http.StatusOK,
		},
		{
			name: "not found - returns 404",
			id:   "nonexistent",
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().Delete(mock.Anything, "nonexistent").
					Return(apperr.NewNotFound("transaction"))
			},
			wantStatus: http.StatusNotFound,
		},
		{
			name: "internal error - returns 500",
			id:   "txn-1",
			mockSetup: func(svc *txnmock.MockTransactionService, log *loggermock.MockLogger) {
				svc.EXPECT().Delete(mock.Anything, "txn-1").
					Return(errors.New("db error"))
				log.EXPECT().Error(mock.Anything, mock.Anything, mock.Anything).Return()
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockSvc := txnmock.NewMockTransactionService(t)
			mockLog := loggermock.NewMockLogger(t)
			tt.mockSetup(mockSvc, mockLog)

			handler := transaction.NewHandler(mockSvc, mockLog)
			w := httptest.NewRecorder()
			r := httptest.NewRequest(http.MethodDelete, "/transactions/"+tt.id, nil)
			r.SetPathValue("id", tt.id)

			handler.Delete(w, r)

			assert.Equal(t, tt.wantStatus, w.Code)

			if tt.wantStatus == http.StatusOK {
				var resp map[string]string
				err := json.NewDecoder(w.Body).Decode(&resp)
				require.NoError(t, err)
				assert.Equal(t, "transaction deleted", resp["message"])
			}
		})
	}
}
