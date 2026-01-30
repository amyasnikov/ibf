package rest

type pageQuery struct {
	Page int `form:"page,default=0"  binding:"min=0"`
	Size int `form:"size,default=50" binding:"min=1"`
}
