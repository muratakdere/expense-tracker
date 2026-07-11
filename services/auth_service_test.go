package services

import (
	"errors"
	"testing"
)

func TestNormalizeAndValidateLoginInput(t *testing.T) {
	tests := []struct {
		name    string
		input   LoginUserInput
		want    LoginUserInput
		wantErr error
	}{
		{
			name: "valid input is normalized",
			input: LoginUserInput{
				Email:    "  MURAT@example.com ",
				Password: "secret123",
			},
			want: LoginUserInput{
				Email:    "murat@example.com",
				Password: "secret123",
			},
		},
		{
			name: "invalid email",
			input: LoginUserInput{
				Email:    "bad-email",
				Password: "secret123",
			},
			wantErr: ErrInvalidLoginInput,
		},
		{
			name: "empty password",
			input: LoginUserInput{
				Email:    "murat@example.com",
				Password: "",
			},
			wantErr: ErrInvalidLoginInput,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeAndValidateLoginInput(tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got != tt.want {
				t.Fatalf("input = %+v, want %+v", got, tt.want)
			}
		})
	}
}
