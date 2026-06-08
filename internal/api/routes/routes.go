package routes

import "github.com/gin-gonic/gin"

type Route struct {
	Method  string
	Path    string
	Handler gin.HandlerFunc
}

var Registry = []Route{}

func Add(route Route) {
	Registry = append(Registry, route)
}
