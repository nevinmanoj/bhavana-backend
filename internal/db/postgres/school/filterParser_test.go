package school

import (
	"strings"
	"testing"

	"github.com/nevinmanoj/bhavana-backend/internal/domain/school"
)

const studentsFrom = "SELECT s.* FROM students s"

func TestBuildStudentQueryInEvent(t *testing.T) {
	yes, no := true, false
	for _, tc := range []struct {
		name    string
		inEvent *bool
		want    string
		notWant string
	}{
		{"in an event", &yes, "WHERE EXISTS (SELECT 1 FROM entry_members", "NOT EXISTS"},
		{"not in any event", &no, "WHERE NOT EXISTS (SELECT 1 FROM entry_members", ""},
		{"no filter", nil, "", "entry_members"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q, _, err := buildStudentQuery(studentsFrom, nil, nil, school.StudentFilter{InEvent: tc.inEvent})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(q, tc.want) {
				t.Errorf("query %q, want it to contain %q", q, tc.want)
			}
			if tc.notWant != "" && strings.Contains(q, tc.notWant) {
				t.Errorf("query %q, want it not to contain %q", q, tc.notWant)
			}
		})
	}
}

// The count must apply the same filter as the list, or the page total lies.
func TestBuildStudentCountQueryInEvent(t *testing.T) {
	no := false
	q, args, err := buildStudentCountQuery("SELECT COUNT(*) FROM students s", []any{int64(7)}, []string{"sc.school_admin = ?"}, school.StudentFilter{InEvent: &no})
	if err != nil {
		t.Fatal(err)
	}
	want := "WHERE sc.school_admin = $1 AND NOT EXISTS (SELECT 1 FROM entry_members em WHERE em.student_id = s.id)"
	if !strings.Contains(q, want) {
		t.Errorf("query %q, want it to contain %q", q, want)
	}
	if len(args) != 1 {
		t.Errorf("args = %v, want only the scope arg: the filter adds none", args)
	}
}
