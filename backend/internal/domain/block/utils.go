package block

import (
	"encoding/json"
	"fmt"
)

func valuePath(fieldName string) string {
	if fieldNameRegexp.MatchString(fieldName) {
		return fmt.Sprintf(`$.%s`, fieldName)
	}

	quotedName, _ := json.Marshal(fieldName)
	return fmt.Sprintf(`$[%s]`, quotedName)
}
