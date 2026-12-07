package service

import (
	"testing"

	"github.com/saniaaww/skillprof/app/model"
)

func TestValidValidationTransition(t *testing.T) {
	tests := []struct {
		name string
		from string
		to   string
		want bool
	}{
		{"pending to approved", model.ValidationStatusPending, model.ValidationStatusApproved, true},
		{"pending to rejected", model.ValidationStatusPending, model.ValidationStatusRejected, true},
		{"pending to revision", model.ValidationStatusPending, model.ValidationStatusRevisionRequired, true},
		{"revision to pending", model.ValidationStatusRevisionRequired, model.ValidationStatusPending, true},
		{"approved is final", model.ValidationStatusApproved, model.ValidationStatusPending, false},
		{"rejected is final", model.ValidationStatusRejected, model.ValidationStatusApproved, false},
		{"pending cannot return to pending", model.ValidationStatusPending, model.ValidationStatusPending, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := validValidationTransition(tt.from, tt.to); got != tt.want {
				t.Fatalf("validValidationTransition(%q, %q) = %v, want %v", tt.from, tt.to, got, tt.want)
			}
		})
	}
}
