package main

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	cityMoscow := "moscow"
	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, min(100, len(cafeList[cityMoscow]))},
	}

	for _, v := range requests {
		moscowQuery := "/cafe?city=" + cityMoscow + "&count=" + strconv.Itoa(v.count)
		response := httptest.NewRecorder()

		req := httptest.NewRequest("GET", moscowQuery, nil)
		handler.ServeHTTP(response, req)

		if strings.Split(strings.TrimSpace(response.Body.String()), ",")[0] == "" {
			require.Equal(t, http.StatusOK, response.Code)
			require.Equal(t, v.want, 0)
			continue
		}
		require.Equal(t, http.StatusOK, response.Code)
		require.Equal(t, v.want, len(strings.Split(strings.TrimSpace(response.Body.String()), ",")))

	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	cityMoscow := "moscow"
	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		moscowQuery := "/cafe?city=" + cityMoscow + "&search=" + v.search
		response := httptest.NewRecorder()

		req := httptest.NewRequest("GET", moscowQuery, nil)
		lowVSearch := strings.ToLower(v.search)
		handler.ServeHTTP(response, req)

		result := strings.Split(strings.TrimSpace(response.Body.String()), " ")

		currentCount := 0
		for _, val := range result {
			if strings.Contains(val, lowVSearch) {
				currentCount = len(strings.Split(val, ","))
			}
		}

		require.Equal(t, http.StatusOK, response.Code)
		require.Equal(t, v.wantCount, currentCount)

	}
}
