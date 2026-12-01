package school

import (
	"testing"

	"github.com/nevinmanoj/bhavana-backend/internal/domain/school"
)

func TestStudentInEntriesErrorResponse(t *testing.T) {
	err := &school.StudentInEntriesError{Events: []string{"Group Dance", "Skit"}}
	resp := GetSchoolDomainErrorResponse(err)
	if resp.StatusCode != 409 {
		t.Errorf("StatusCode = %d, want 409", resp.StatusCode)
	}
	want := "This student is in an entry for Group Dance, Skit. Remove them from the entry first, then delete the student."
	if resp.Message != want {
		t.Errorf("Message = %q, want %q", resp.Message, want)
	}
}
