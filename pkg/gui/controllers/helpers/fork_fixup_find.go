package helpers

import "errors"

// noBaseCommitError explains why none of the blamed commits can be the base commit. Each blamed
// commit is either in HEAD's history, where a main branch reaches it (it is merged), or it is not
// in the checked-out branch at all.
func (self *FixupHelper) noBaseCommitError(blamed []string) error {
	for _, hash := range blamed {
		reached, err := self.c.Git().Commit.HeadReaches(hash)
		if err != nil {
			return err
		}
		if !reached {
			return errors.New(self.c.Tr.BaseCommitNotInCheckedOutBranch)
		}
	}
	return errors.New(self.c.Tr.BaseCommitIsAlreadyOnMainBranch)
}
