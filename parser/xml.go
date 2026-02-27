package parser

import (
	"LocationProvider/model/dto/location"
	"encoding/xml"
	"net/http"
)

type XMLParser struct {
}

func (parser XMLParser) Parser(writer http.ResponseWriter, l location.Location) {
	writer.Header().Set("Content-Type", "application/xml")
	xmlBytes, err := xml.Marshal(l)
	if err != nil {
		writer.Write([]byte(err.Error()))
	}
	writer.Write([]byte(xml.Header))
	writer.Write(xmlBytes)
	writer.WriteHeader(http.StatusOK)
}
