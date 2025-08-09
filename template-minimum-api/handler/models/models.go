// Package models contains models for request and response for HTTP handlers
package models

type GreetRequest struct {
	Name string `json:"name" binding:"required"`
	From string `json:"string" binding:"required"`
}

type GreetResponse struct {
	Message string `json:"message"`
}
