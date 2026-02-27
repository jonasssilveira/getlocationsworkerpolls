package parser

import "net/http"

type Parser interface {
	Parser(writer http.ResponseWriter)
}
