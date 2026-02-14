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

func (l *fakeLogger) Info(message string, extra ...any) {
	l.infoCalls++
}

func (l *fakeLogger) Warning(message string, extra ...any) {
	l.warningCalls++
}

func (l *fakeLogger) Error(message string, extra ...any) {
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
