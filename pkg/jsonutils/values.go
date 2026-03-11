//

package jsonutils

// Deprecated
func (this *JSONString) Value() string {
	return this.data
}

// Deprecated
func (this *JSONInt) Value() int64 {
	return this.data
}

// Deprecated
func (this *JSONFloat) Value() float64 {
	return this.data
}

// Deprecated
func (this *JSONBool) Value() bool {
	return this.data
}

// Deprecated
func (this *JSONDict) Value() map[string]JSONObject {
	mapJson, _ := this.GetMap()
	return mapJson
}

// Deprecated
func (this *JSONArray) Value() []JSONObject {
	arrJson, _ := this.GetArray()
	return arrJson
}
