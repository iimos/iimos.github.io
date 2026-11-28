//go:build js && wasm

package main

import "syscall/js"

// validateUCUM is the JavaScript binding for validateUnit.
func validateUCUM(this js.Value, inputs []js.Value) interface{} {
	if len(inputs) == 0 {
		return js.ValueOf(map[string]interface{}{
			"valid":  false,
			"reason": "No input provided",
		})
	}

	res := validateUnit(inputs[0].String())
	return js.ValueOf(map[string]interface{}{
		"valid":  res.Valid,
		"reason": res.Reason,
	})
}

// convertUCUM is the JavaScript binding for convertValue.
// Inputs: value (string), from unit (string), to unit (string).
func convertUCUM(this js.Value, inputs []js.Value) interface{} {
	if len(inputs) < 3 {
		return js.ValueOf(map[string]interface{}{
			"ok":    false,
			"error": "Expected value, source unit and target unit",
		})
	}

	res := convertValue(inputs[0].String(), inputs[1].String(), inputs[2].String())
	if !res.OK {
		return js.ValueOf(map[string]interface{}{
			"ok":    false,
			"error": res.Error,
		})
	}

	return js.ValueOf(map[string]interface{}{
		"ok":    true,
		"value": res.Value,
		"from":  res.From,
		"to":    res.To,
		"exact": res.Exact,
	})
}

func main() {
	// Expose the functions to JavaScript.
	js.Global().Set("validateUCUM", js.FuncOf(validateUCUM))
	js.Global().Set("convertUCUM", js.FuncOf(convertUCUM))

	// Keep the Go program running.
	select {}
}
