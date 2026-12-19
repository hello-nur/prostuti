package api

import (
	"go.laravel.com/web"

	"app/handlers/parents"
)

// ParentChildren are the summaries of the children the signed-in parent follows.
func ParentChildren(r *web.Request) *web.Response {
	children, err := parents.Children(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"children": children})
}

// LinkChild links the signed-in parent to a child with the child's code.
func LinkChild(r *web.Request) *web.Response {
	if _, resp := parents.Link(r); resp != nil {
		return resp
	}

	return ParentChildren(r).WithStatus(201)
}
