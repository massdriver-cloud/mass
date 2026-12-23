package environment

import (
	"fmt"
	"regexp"
	"strings"
)

var localIDPattern = regexp.MustCompile(`^[a-z0-9]{1,20}$`)

// ValidateForkID checks that newID is the fork's own ID within the project,
// such as "dev2", rather than a full environment ID. The server answers an
// invalid one with only "rollback".
func ValidateForkID(parentID, newID string) error {
	if localIDPattern.MatchString(newID) {
		return nil
	}
	example := "dev2"
	if project, _, ok := strings.Cut(parentID, "-"); ok {
		if local, found := strings.CutPrefix(newID, project+"-"); found && localIDPattern.MatchString(local) {
			example = local
		}
	}
	return fmt.Errorf("new-ID %q must be the environment's own ID without the project, 1 to 20 lowercase letters and digits with no dashes, e.g. %q", newID, example)
}
