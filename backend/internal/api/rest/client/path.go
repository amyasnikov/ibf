package client

import (
	"errors"
	"strconv"
)

var errInvalidPath = errors.New("invalid path")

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
	blockByTemplateListPath = path{
		entity: "blocks",
		parent: "blocktemplates",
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
	if len(parts) == 0 {
		return path{}, errInvalidPath
	}
	if len(parts) == 1 {
		return path{
			entity: parts[0],
		}, nil
	}
	if len(parts) == 2 {
		id, err := parsePathID(parts[1])
		if err != nil {
			return path{}, errInvalidPath
		}
		return path{
			entity: parts[0],
			id:     id,
		}, nil
	}
	if len(parts) == 3 {
		id, err := parsePathID(parts[1])
		if err != nil {
			return path{}, errInvalidPath
		}
		return path{
			entity: parts[2],
			parent: parts[0],
			id:     id,
		}, nil
	}
	return path{}, errInvalidPath
}

func (p path) isSameType(other path) bool {
	return p.entity == other.entity && p.parent == other.parent && p.hasId() == other.hasId()
}

func (p path) hasId() bool {
	return p.id != 0
}

func parsePathID(raw string) (int64, error) {
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return 0, errInvalidPath
	}
	return id, nil
}
