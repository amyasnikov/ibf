package apiclient

import (
	"errors"
	"strconv"
)

var invalidPath = errors.New("invalid path")

var (
	infraListPath = path{
		entity: "infras",
	}
	infraDetailPath = path{
		entity: "infras",
		id:     1,
	}
	tenantListPath = path{
		entity: "tenants",
	}
	tenantDetailPath = path{
		entity: "tenants",
		id:     1,
	}
	providerTypeListPath = path{
		entity: "providertypes",
		parent: "infras",
		id:     1,
	}
	providerTypeDetailPath = path{
		entity: "providertypes",
		id:     1,
	}
	providerListPath = path{
		entity: "providers",
		parent: "infras",
		id:     1,
	}
	providerDetailPath = path{
		entity: "providers",
		id:     1,
	}
	blockTemplateListPath = path{
		entity: "blocktemplates",
		parent: "infras",
		id:     1,
	}
	blockTemplateDetailPath = path{
		entity: "blocktemplates",
		id:     1,
	}
	blockListPath = path{
		entity: "blocks",
		parent: "tenants",
		id:     1,
	}
	blockDetailPath = path{
		entity: "blocks",
		id:     1,
	}
)

type path struct {
	entity string
	parent string
	id     int64
}

func newPath(parts []string) (path, error) {
	if len(parts) == 1 {
		return path{
			entity: parts[0],
		}, nil
	}
	if len(parts) == 2 {
		id, err := strconv.Atoi(parts[1])
		if err != nil {
			return path{}, invalidPath
		}
		return path{
			entity: parts[0],
			id:     int64(id),
		}, nil
	}
	if len(parts) == 3 {
		id, err := strconv.Atoi(parts[1])
		if err != nil {
			return path{}, invalidPath
		}
		return path{
			entity: parts[2],
			parent: parts[0],
			id:     int64(id),
		}, nil
	}
	return path{}, invalidPath
}

func (p path) isSameType(other path) bool {
	return p.entity == other.entity && p.parent == other.parent && p.hasId() == other.hasId()
}

func (p path) hasId() bool {
	return p.id != 0
}
