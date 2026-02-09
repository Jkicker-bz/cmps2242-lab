package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandlers(t *testing.T) {
	tests := []struct {
		name           string
		handler        http.HandlerFunc
		expectedStatus int
		expectedBody   string
		isDynamic      bool // Helper to handle the changing time string
	}{
		{
			name:           "Home Handler",
			handler:        home,
			expectedStatus: http.StatusOK,
			expectedBody:   "Welcome to the Shapes API\n",
		},
		{
			name:           "Health Handler",
			handler:        health,
			expectedStatus: http.StatusOK,
			expectedBody:   "Server is running\n",
		},
		{
			name:           "About Handler",
			handler:        about,
			expectedStatus: http.StatusOK,
			expectedBody:   "Antonio\n",
		},
		{
			name:           "Quote Handler", 
			handler:        getQuote,
			expectedStatus: http.StatusOK,
			expectedBody:   "There are no accidents. – Master Oogway\n",
		},
		{
			name:           "Time Handler",
			handler:        getTime,
			expectedStatus: http.StatusOK,
			expectedBody:   "", 
			isDynamic:      true,   // Flag to use a different assertion
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a fake HTTP request 
			req := httptest.NewRequest("GET", "/", nil)
			// Create a response recorder
			rr := httptest.NewRecorder()

			// Call the handler 
			tt.handler.ServeHTTP(rr, req)

			// Assert Status Code is 200 
			if rr.Code != tt.expectedStatus {
				t.Errorf("%s: got status %v, want %v", tt.name, rr.Code, tt.expectedStatus)
			}

			// Assert Response Body
			if tt.isDynamic == true{
				// /time only checks for a response
				if len(rr.Body.String()) == 0 {
					t.Errorf("%s: expected a time string, but got an empty body", tt.name)
				}
			} else {
				// All others checks for exact match
				if rr.Body.String() != tt.expectedBody {
					t.Errorf("%s: got body %q, want %q", tt.name, rr.Body.String(), tt.expectedBody)
				}
			}
		})
	}
}