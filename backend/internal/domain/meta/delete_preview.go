package meta

type DeletePreview struct {
	Target             DeletePreviewTarget  `json:"target"`
	CanDelete          bool                 `json:"can_delete"`
	PreventingDeletion DeletePreviewSection `json:"preventing_deletion"`
	CascadeDeleted     DeletePreviewSection `json:"cascade_deleted"`
}

type DeletePreviewTarget struct {
	Entity EntityType `json:"entity"`
	ID     int64      `json:"id"`
	Name   string     `json:"name"`
}

type DeletePreviewImpact struct {
	PreventingDeletion []DeletePreviewEntity
	CascadeDeleted     []DeletePreviewEntity
}

type DeletePreviewSection struct {
	Total    int                   `json:"total"`
	Entities []DeletePreviewEntity `json:"entities"`
}

type DeletePreviewEntity struct {
	Entity EntityType `json:"entity"`
	Total  int        `json:"total"`
	Items  []Link     `json:"items"`
}

func NewDeletePreview(
	target DeletePreviewTarget,
	preventingDeletion []DeletePreviewEntity,
	cascadeDeleted []DeletePreviewEntity,
) DeletePreview {
	res := DeletePreview{
		Target: target,
		PreventingDeletion: DeletePreviewSection{
			Entities: preventingDeletion,
		},
		CascadeDeleted: DeletePreviewSection{
			Entities: cascadeDeleted,
		},
	}
	res.Clean()
	return res
}

func NewDeletePreviewFromImpact(
	target DeletePreviewTarget,
	impact DeletePreviewImpact,
) DeletePreview {
	return NewDeletePreview(target, impact.PreventingDeletion, impact.CascadeDeleted)
}

func (p *DeletePreview) Clean() {
	p.PreventingDeletion.Clean()
	p.CascadeDeleted.Clean()
	p.CanDelete = p.PreventingDeletion.Total == 0
}

func (s *DeletePreviewSection) Clean() {
	if s.Entities == nil {
		s.Entities = []DeletePreviewEntity{}
	}
	total := 0
	for i := range s.Entities {
		s.Entities[i].Clean()
		total += s.Entities[i].Total
	}
	s.Total = total
}

func (e *DeletePreviewEntity) Clean() {
	if e.Items == nil {
		e.Items = []Link{}
	}
	e.Total = len(e.Items)
}
