package toolimpl

// StringParam reads an optional string parameter from a tool call's decoded
// JSON arguments. An absent parameter, or one that is not a JSON string,
// yields "". The value is returned verbatim: leading and trailing space can
// be significant (a grep pattern of " ", file content, a shell command), so
// no trimming happens here or in RequireStringParam.
func StringParam(params map[string]interface{}, name string) string {
	value, _ := params[name].(string)
	return value
}

// RequireStringParam reads a required string parameter. When the parameter
// is absent, is not a JSON string, or is empty, ok is false and missing is
// the error result to return to the caller, naming the parameter that is
// actually missing. A whitespace-only value counts as present: searching
// for a space, or replacing one, is a legitimate tool call.
func RequireStringParam(params map[string]interface{}, name string) (value string, missing ToolResult, ok bool) {
	value = StringParam(params, name)
	if value == "" {
		return "", ToolResult{Success: false, Error: "missing required param: " + name}, false
	}
	return value, ToolResult{}, true
}
