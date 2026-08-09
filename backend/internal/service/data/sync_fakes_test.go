package data

import (
	"context"

	"github.com/amyasnikov/iacinator/internal/domain/datasource"
)

type fakeLogger struct {
	infoCalls    int
	warningCalls int
	errorCalls   int
}

func (l *fakeLogger) LogInfo(message string, extra ...any) {
	l.infoCalls++
}

func (l *fakeLogger) LogWarning(message string, extra ...any) {
	l.warningCalls++
}

func (l *fakeLogger) LogError(message string, extra ...any) {
	l.errorCalls++
}

type fakeGitCloner struct {
	cloneFunc func(ctx context.Context, ds *datasource.GitDataSource, dir string) error
}

func (c fakeGitCloner) CloneTo(ctx context.Context, ds *datasource.GitDataSource, dir string) error {
	if c.cloneFunc != nil {
		return c.cloneFunc(ctx, ds, dir)
	}
	return nil
}
