package audit

import (
	"strconv"

	"github.com/amyasnikov/infrabuf/internal/domain/meta"
)

func ChangesFromDeletePreview(preview meta.DeletePreview) []Change {
	changes := []Change{}
	for _, group := range preview.CascadeDeleted.Entities {
		for _, item := range group.Items {
			changes = append(changes, Change{
				Op:   "remove",
				Path: "/" + string(group.Entity) + "/" + strconv.FormatInt(item.ID, 10),
				Old:  meta.EntityLink{EntityType: group.Entity, ID: item.ID, Name: item.Name},
			})
		}
	}
	return changes
}
