package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/getkin/kin-openapi/openapi2"
	"github.com/getkin/kin-openapi/openapi2conv"
	"log"
	"os"
	"sigs.k8s.io/yaml"
)

func main() {
	data, e := os.ReadFile("docs/swagger.json")
	if e != nil {
		log.Fatal(e)
	}
	var v2 openapi2.T
	if e = json.Unmarshal(data, &v2); e != nil {
		log.Fatal(e)
	}
	v3, e := openapi2conv.ToV3(&v2)
	if e != nil {
		log.Fatal(e)
	}
	if e = v3.Validate(context.Background()); e != nil {
		log.Fatal(e)
	}
	jsonData, e := json.Marshal(v3)
	if e != nil {
		log.Fatal(e)
	}
	out, e := yaml.JSONToYAML(jsonData)
	if e != nil {
		log.Fatal(e)
	}
	if e = os.MkdirAll("api", 0755); e != nil {
		log.Fatal(e)
	}
	if e = os.WriteFile("api/openapi.yaml", out, 0644); e != nil {
		log.Fatal(e)
	}
	original, e := os.ReadFile("docs/swagger.yaml")
	if e != nil {
		log.Fatal(e)
	}
	if e = os.WriteFile("api/swagger.yaml", original, 0644); e != nil {
		log.Fatal(e)
	}
	fmt.Println("OpenAPI 3 validation passed; exported api/openapi.yaml and api/swagger.yaml")
}
