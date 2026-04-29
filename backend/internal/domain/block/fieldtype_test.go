package block

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBaseFieldNameAsPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		want string
	}{
		{name: "region", want: "$.region"},
		{name: "_region1", want: "$._region1"},
		{name: "region name", want: `$["region name"]`},
		{name: "region-name", want: `$["region-name"]`},
		{name: `region"name`, want: `$["region\"name"]`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tt.want, valuePath(tt.name))
			assert.Equal(t, tt.want, BaseField{Name: tt.name}.nameAsPath())
		})
	}
}
