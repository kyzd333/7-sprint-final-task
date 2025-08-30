package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	reqCounts := []int{
		0, 1, 2, 100,
	}

	for _, count := range reqCounts {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(
			http.MethodGet, fmt.Sprintf("/cafe?city=moscow&count=%d", count), nil,
		)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		var expected int
		maxPossibleCount := len(cafeList[req.URL.Query().Get("city")])
		if maxPossibleCount > count {
			expected = count
		} else {
			expected = maxPossibleCount
		}

		responseData := strings.Split(strings.TrimSpace(response.Body.String()), ",")
		actual := len(responseData)
		if actual == 1 && responseData[0] == "" {
			actual = 0
		}

		// t.Logf("count_par: %d, expected: %d, actual: %d", count, expected, actual)
		assert.Equal(t, expected, actual)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		search    string // передаваемое значение search
		wantCount int    // ожидаемое количество кафе в ответе
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, request := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest(
			http.MethodGet, fmt.Sprintf("/cafe?city=moscow&search=%s", request.search), nil,
		)

		handler.ServeHTTP(response, req)
		require.Equal(t, http.StatusOK, response.Code)

		responseData := strings.Split(strings.TrimSpace(response.Body.String()), ",")

		dataLen := len(responseData)
		if dataLen == 1 && responseData[0] == "" {
			dataLen = 0
		}
		assert.Equal(t, request.wantCount, dataLen)

		// t.Logf("respData: %v, search: %s, want: %d, actual: %d", responseData, request.search, request.wantCount, dataLen)

		if dataLen == 0 {
			continue
		}

		for _, cafe := range responseData {
			assert.True(t, strings.Contains(strings.ToLower(cafe), request.search))
		}
	}
}
