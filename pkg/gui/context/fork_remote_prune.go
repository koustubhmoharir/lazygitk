package context

// Fork: RemoteName is the remote whose branches are listed, which is the remote
// that prune (g p) acts on. It is empty before a remote is entered.
func (self *RemoteBranchesContext) RemoteName() string {
	return self.titleRef
}
