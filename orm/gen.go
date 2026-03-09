package orm

import (
	"github.com/bestows-Z/fly"
	"gorm.io/gen"
)

// GenContext gen上下文
type GenContext struct {
	DSN string
	g   *gen.Generator
	ctx *fly.Context
}

func NewGen(dsn string) *GenContext {
	return &GenContext{DSN: dsn}
}
