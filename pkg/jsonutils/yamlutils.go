//

package jsonutils

import "github.com/ghodss/yaml"

func ParseYAML(str string) (JSONObject, error) {
	jsonBytes, err := yaml.YAMLToJSON([]byte(str))
	if err != nil {
		return nil, err
	}
	return Parse(jsonBytes)
}

func yamlString(obj JSONObject) string {
	yamlBytes, _ := yaml.JSONToYAML([]byte(obj.String()))
	return string(yamlBytes)
}

func (this *JSONValue) YAMLString() string {
	return yamlString(this)
}

func (this *JSONString) YAMLString() string {
	return yamlString(this)
}

func (this *JSONInt) YAMLString() string {
	return yamlString(this)
}

func (this *JSONFloat) YAMLString() string {
	return yamlString(this)
}

func (this *JSONBool) YAMLString() string {
	return yamlString(this)
}

func (this *JSONArray) YAMLString() string {
	return yamlString(this)
}

func (this *JSONDict) YAMLString() string {
	return yamlString(this)
}
