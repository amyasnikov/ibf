package meta

type Counter struct {
	Name  string
	Count int
}

type RelatedField struct {
	FieldName   string
	ID          int64
	DisplayName string
}

func (c Counter) isMetaAttr() {
}

func (rf RelatedField) isMetaAttr() {
}

type metaAttr interface {
	isMetaAttr()
}
