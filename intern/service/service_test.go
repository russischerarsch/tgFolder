package service_test

import (
	"strings"
	"testing"
	"tgFolder/intern/domain"
	"tgFolder/intern/mocks"
	"tgFolder/intern/service"

	"github.com/stretchr/testify/assert"
)

func TestCreateUser_success(t *testing.T) {
	repo := mocks.NewRepoInterface(t)
	serv := service.NewService(repo)

	testCases := []struct {
		CaseName   string
		Name       string
		TelegramID int64
		WantErr    error
	}{
		{
			CaseName:   "null ID",
			Name:       "Alice",
			TelegramID: 0,
			WantErr:    domain.ErrInvalidID,
		},
		{
			CaseName:   "negative ID",
			Name:       "Alice",
			TelegramID: -1,
			WantErr:    domain.ErrInvalidID,
		},
		{
			CaseName:   "empty Name",
			Name:       "",
			TelegramID: 11,
			WantErr:    domain.ErrNoName,
		},
		{
			CaseName:   "long Name",
			Name:       strings.Repeat("a", 101),
			TelegramID: 11,
			WantErr:    domain.ErrTooLongName,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.Name, func(t *testing.T) {
			err := serv.CreateUser(t.Context(), testCase.TelegramID, testCase.Name)
			assert.ErrorIs(t, testCase.WantErr, err)
		})
	}

}
