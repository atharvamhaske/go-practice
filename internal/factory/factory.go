package factory

import (
	"fmt"
	"github.com/atharvamhaske/go-practice/internal/config"
)

type DatabaseClient struct{}

func (db *DatabaseClient) SaveUser(name string) {
	fmt.Println("user saved", name)
}

// here (name string) is paramater and this method has no return type it just prints

func (db *DatabaseClient) GetUser(name string) string {
	return "user found is:" + name
}

// here the string in the last is the return type this method is returning back here and we are here taking name as parameter too.

type Factory interface {
	CreateDBClient() *DatabaseClient
}

type DefaultFactory struct {
	DBConfig config.DBConfig
}

func NewFactory(cfg config.DBConfig) *DefaultFactory {
	return &DefaultFactory{DBConfig: cfg}
} // this method return type is pointer that means it promises to return a pointer to a DefaultFactory struct but &DefaultFactory{DBConfig: cfg} creates new struct and returns its memory address, which is exactly *DefaultFactory

func (f *DefaultFactory) CreateDBClient() *DatabaseClient {
	fmt.Printf("connecting to DB at %s:%d...", f.DBConfig.HOST, f.DBConfig.PORT)
	return &DatabaseClient{}
}
