package meta

type DeletePreview struct {
	Target    DeletePreviewTarget `json:"target"`
	CanDelete bool                `json:"can_delete"`
	DeletePreviewImpact
}

type DeletePreviewTarget struct {
	Entity EntityType `json:"entity"`
	ID     int64      `json:"id"`
	Name   string     `json:"name"`
}

type DeletePreviewImpact struct {
	PreventingDeletion DeletePreviewSection `json:"preventing_deletion"`
	CascadeDeleted     DeletePreviewSection `json:"cascade_deleted"`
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

func NewDeletePreviewImpact(
	preventingDeletion []DeletePreviewEntity,
	cascadeDeleted []DeletePreviewEntity,
) DeletePreviewImpact {
	res := DeletePreviewImpact{
		PreventingDeletion: DeletePreviewSection{
			Entities: preventingDeletion,
		},
		CascadeDeleted: DeletePreviewSection{
			Entities: cascadeDeleted,
		},
	}
	res.clean()
	return res
}

func NewDeletePreview(
	target DeletePreviewTarget,
	impact DeletePreviewImpact,
) DeletePreview {
	res := DeletePreview{
		Target:              target,
		DeletePreviewImpact: impact,
	}
	res.clean()
	return res
}

func (p *DeletePreview) clean() {
	p.DeletePreviewImpact.clean()
	p.CanDelete = p.PreventingDeletion.Total == 0
}

func (i *DeletePreviewImpact) clean() {
	i.PreventingDeletion.clean()
	i.CascadeDeleted.clean()
}

func (s *DeletePreviewSection) clean() {
	if s.Entities == nil {
		s.Entities = []DeletePreviewEntity{}
	}
	total := 0
	for i := range s.Entities {
		s.Entities[i].clean()
		total += s.Entities[i].Total
	}
	s.Total = total
}

func (e *DeletePreviewEntity) clean() {
	if e.Items == nil {
		e.Items = []Link{}
	}
	e.Total = len(e.Items)
}
