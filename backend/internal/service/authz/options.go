package authz

type options struct {
	owningTeamID   int64
	consumerTeamID int64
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

func WithConsumerTeamID(teamID int64) AuthorizerOption {
	return func(o *options) {
		o.consumerTeamID = teamID
	}
}
