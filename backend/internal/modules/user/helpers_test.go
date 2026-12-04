package user_test

import "pjj/internal/platform/database"

func pageOf(limit int) database.Page {
	return database.Page{Limit: limit}
}

func ptr(value string) *string {
	return &value
}
