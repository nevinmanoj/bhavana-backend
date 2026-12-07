package school

import (
	"testing"

	"github.com/nevinmanoj/bhavana-backend/internal/domain/school"
)

func TestStudentInEntriesErrorResponse(t *testing.T) {
	tests := []struct {
		action string
		want   string
	}{
		{school.StudentActionDelete, "This student is in an entry for Group Dance, Skit. Remove them from the entry first, then delete the student."},
		{school.StudentActionEdit, "This student is in an entry for Group Dance, Skit. Remove them from the entry first, then edit the student."},
	}
	for _, tt := range tests {
		err := &school.StudentInEntriesError{Events: []string{"Group Dance", "Skit"}, Action: tt.action}
		resp := GetSchoolDomainErrorResponse(err)
		if resp.StatusCode != 409 {
			t.Errorf("%s: StatusCode = %d, want 409", tt.action, resp.StatusCode)
		}
		if resp.Message != tt.want {
			t.Errorf("%s: Message = %q, want %q", tt.action, resp.Message, tt.want)
		}
	}
}
