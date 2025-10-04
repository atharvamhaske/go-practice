package user

import "fmt"

type Controller struct {
	service *Service
}

func NewController(s *Service) *Controller {
	return &Controller{service: s}
}

func (c *Controller) HandleCreateUser(name string) {
	fmt.Println("received request to create user:", name)
	c.service.CreateUser(name)
}

func (c *Controller) HandleGetUser(name string) {
	fmt.Println("received request to get user:", name)
	result := c.service.GetUser(name)
	fmt.Println("Response:", result)
}