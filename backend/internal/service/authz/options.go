package authz

type options struct {
	owningTeamID  int64
	granteeTeamID int64
}

type AuthorizerOption func(*options)

func getOptions(opts ...AuthorizerOption) *options {
	o := &options{}
	for _, option := range opts {
		option(o)
	}
	return o
}

func WithOwningTeamID(teamID int64) AuthorizerOption {
	return func(o *options) {
		o.owningTeamID = teamID
	}
}

func WithGranteeTeamID(teamID int64) AuthorizerOption {
	return func(o *options) {
		o.granteeTeamID = teamID
	}
}
