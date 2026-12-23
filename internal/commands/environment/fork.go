package environment

import (
	"fmt"
	"regexp"
	"strings"
)

// localIDPattern is the server's rule for the id in createEnvironment and
// forkEnvironment.
var localIDPattern = regexp.MustCompile(`^[a-z0-9]{1,20}$`)

// ValidateForkID checks that newID is the fork's own ID within the project,
// such as "dev2", rather than a full environment ID. The server answers an
// invalid one with only "rollback".
func ValidateForkID(newID string) error {
	if localIDPattern.MatchString(newID) {
		return nil
	}
	example := "dev2"
	if i := strings.LastIndex(newID, "-"); i >= 0 && localIDPattern.MatchString(newID[i+1:]) {
		example = newID[i+1:]
	}
	return fmt.Errorf("new-ID %q must be the environment's own ID without the project, 1 to 20 lowercase letters and digits with no dashes, e.g. %q", newID, example)
}
