package agent

import (
	"designtool/internal/editor"
	"designtool/internal/model"
)

type collectionArgs struct {
	Name  string   `json:"name"`
	Modes []string `json:"modes,omitempty" description:"mode names, e.g. [\"Light\",\"Dark\"]"`
}

type modeArgs struct {
	Collection string `json:"collection"`
	Name       string `json:"name"`
}

type variableArgs struct {
	Collection string            `json:"collection" description:"collection ID or name"`
	Name       string            `json:"name" description:"slash-grouped name, e.g. color/bg/primary"`
	Type       string            `json:"type" enum:"COLOR,FLOAT,STRING,BOOLEAN"`
	Values     map[string]string `json:"values" description:"mode name or ID -> value"`
}

type setValueArgs struct {
	Variable string `json:"variable" description:"variable ID or name"`
	Mode     string `json:"mode"`
	Value    string `json:"value"`
}

type bindArgs struct {
	Node     string `json:"node"`
	Property string `json:"property" enum:"fill,stroke,cornerRadius,gap,padding,opacity,width,height,characters,visible,fontSize,strokeWeight"`
	Variable string `json:"variable" description:"variable ID or name; empty unbinds"`
}

type nodeModeArgs struct {
	Node       string `json:"node"`
	Collection string `json:"collection"`
	Mode       string `json:"mode" description:"mode name or ID; empty uses the default"`
}

func (t *tools) variableTools() {
	add(t, "list_variables", "Lists variable collections, modes and variables with values per mode.",
		func(e *editor.Editor, _ struct{}) (any, error) {
			return map[string]any{"collections": e.Doc.Collections, "variables": e.Doc.Variables}, nil
		})
	add(t, "create_variable_collection", "Creates a variable collection with modes.", func(e *editor.Editor, in collectionArgs) (any, error) {
		return e.CreateCollection(in.Name, in.Modes...), nil
	})
	add(t, "add_variable_mode", "Adds a mode to a collection.", func(e *editor.Editor, in modeArgs) (any, error) {
		return e.AddMode(in.Collection, in.Name)
	})
	add(t, "create_variable", "Creates a variable with values per mode.", func(e *editor.Editor, in variableArgs) (any, error) {
		return e.CreateVariable(in.Collection, in.Name, model.VarType(in.Type), in.Values)
	})
	add(t, "set_variable_value", "Sets a variable's value for a mode; bound layers update.", func(e *editor.Editor, in setValueArgs) (any, error) {
		return "set", e.SetVariableValue(in.Variable, in.Mode, in.Value)
	})
	add(t, "bind_variable", "Binds a layer property to a variable (empty variable unbinds).", func(e *editor.Editor, in bindArgs) (any, error) {
		if in.Variable == "" {
			e.Unbind(in.Node, in.Property)
			return "unbound", nil
		}
		return "bound", e.Bind(in.Node, in.Property, in.Variable)
	})
	add(t, "set_layer_mode", "Chooses which mode of a collection a layer and its children use (e.g. preview Dark).",
		func(e *editor.Editor, in nodeModeArgs) (any, error) {
			return "set", e.SetNodeMode(in.Node, in.Collection, in.Mode)
		})
	add(t, "delete_variable", "Deletes a variable and unbinds it.", func(e *editor.Editor, in struct {
		Variable string `json:"variable"`
	}) (any, error) {
		e.DeleteVariable(in.Variable)
		return "deleted", nil
	})
}
