package utils

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestGenerateRandomPassword(t *testing.T) {
	pw := GenerateRandomPassword()
	if len(pw) != 16 {
		t.Fatalf("expected password length 16, got %d", len(pw))
	}

	hasLower := strings.ContainsAny(pw, lowerChars)
	hasUpper := strings.ContainsAny(pw, upperChars)
	hasDigit := strings.ContainsAny(pw, digitChars)
	hasSpecial := strings.ContainsAny(pw, specialChars)

	if !hasLower || !hasUpper || !hasDigit || !hasSpecial {
		t.Errorf("password %q missing required character classes (lower=%v, upper=%v, digit=%v, special=%v)",
			pw, hasLower, hasUpper, hasDigit, hasSpecial)
	}
}

func TestSplitArgs(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []string
		wantErr bool
	}{
		{
			name:  "simple args with extra spaces",
			input: "add   --type   user   --name   alice",
			want:  []string{"add", "--type", "user", "--name", "alice"},
		},
		{
			name:  "quoted password with spaces",
			input: `add -t user -n alice -p "my secret pass!"`,
			want:  []string{"add", "-t", "user", "-n", "alice", "-p", "my secret pass!"},
		},
		{
			name:    "unterminated quote",
			input:   `add -t user -n "alice`,
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := SplitArgs(tc.input)
			if (err != nil) != tc.wantErr {
				t.Fatalf("SplitArgs(%q) error = %v, wantErr %v", tc.input, err, tc.wantErr)
			}
			if !tc.wantErr {
				if len(got) != len(tc.want) {
					t.Fatalf("SplitArgs(%q) = %v, want %v", tc.input, got, tc.want)
				}
				for i := range got {
					if got[i] != tc.want[i] {
						t.Errorf("arg[%d] = %q, want %q", i, got[i], tc.want[i])
					}
				}
			}
		})
	}
}

func TestValidateRoleAttrs(t *testing.T) {
	valid, limit, err := ValidateRoleAttrs([]string{"login", "connlimit=5", "createdb"})
	if !valid || err != nil || limit != 5 {
		t.Fatalf("expected valid=true, limit=5, err=nil; got valid=%v, limit=%d, err=%v", valid, limit, err)
	}

	valid, _, err = ValidateRoleAttrs([]string{"connlimit=0"})
	if valid || err == nil {
		t.Fatalf("expected connlimit=0 to fail validation")
	}

	valid, _, err = ValidateRoleAttrs([]string{"invalid_attr"})
	if valid || err == nil {
		t.Fatalf("expected invalid_attr to fail validation")
	}
}

func TestModRolAttrs(t *testing.T) {
	got := ModRolAttrs([]string{"login", "createdb", "superadmin", "createrole"})
	if len(got) != 2 || got[0] != "superadmin" || got[1] != "login" {
		t.Fatalf("expected [superadmin login], got %v", got)
	}
}

func TestResetCommandFlags(t *testing.T) {
	cmd := &cobra.Command{Use: "test"}
	cmd.Flags().StringP("name", "n", "", "name")
	_ = cmd.Flags().Set("name", "alice")

	if !cmd.Flags().Changed("name") {
		t.Fatalf("expected flag 'name' to be marked Changed")
	}

	ResetCommandFlags(cmd)

	if cmd.Flags().Changed("name") {
		t.Errorf("expected flag 'name' Changed to be false after ResetCommandFlags")
	}
	val, _ := cmd.Flags().GetString("name")
	if val != "" {
		t.Errorf("expected flag 'name' value to be empty, got %q", val)
	}
}
