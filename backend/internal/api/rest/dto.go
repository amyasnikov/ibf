package rest

type pageQuery struct {
	Page int `form:"page,default=1"  binding:"min=1"`
	Size int `form:"size,default=50" binding:"min=1"`
}
