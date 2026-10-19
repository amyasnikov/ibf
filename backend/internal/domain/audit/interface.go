package audit

type snapshoter interface {
	Snapshot() (any, error)
}
