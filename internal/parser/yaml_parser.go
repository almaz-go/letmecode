
package parser



import (

	"os"



	"gopkg.in/yaml.v3"

)



// Field represents a single property in the entity.

type Field struct {

	Name string `yaml:"name"`

	Type string `yaml:"type"`

}



// Schema represents the entire entity definition.

type Schema struct {

	Entity string  `yaml:"entity"`

	Fields []Field `yaml:"fields"`

}



// ParseSchema reads a YAML file and unmarshals it into a Schema struct.

func ParseSchema(filepath string) (*Schema, error) {

	data, err := os.ReadFile(filepath)

	if err != nil {

		return nil, err

	}



	var schema Schema

	if err := yaml.Unmarshal(data, &schema); err != nil {

		return nil, err

	}



	return &schema, nil

}

