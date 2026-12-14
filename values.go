package graphql

import (
	"encoding/json"
	"fmt"
	"math"
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/dimandzhi/graphql/gqlerrors"
	"github.com/dimandzhi/graphql/language/ast"
	"github.com/dimandzhi/graphql/language/kinds"
	"github.com/dimandzhi/graphql/language/printer"
)

// Prepares an object map of variableValues of the correct type based on the
// provided variable definitions and arbitrary input. If the input cannot be
// parsed to match the variable definitions, a GraphQLError will be returned.
//
// A variable given null is an explicit null, *ast.NullValue, as a null literal
// gives. A variable not given is nil (or its default): an argument or an input
// object field using it gets its own default, or is left out.
func getVariableValues(
	schema Schema,
	definitionASTs []*ast.VariableDefinition,
	inputs map[string]any) (map[string]any, error) {
	values := map[string]any{}
	for _, defAST := range definitionASTs {
		if defAST == nil || defAST.Variable == nil || defAST.Variable.Name == nil {
			continue
		}
		varName := defAST.Variable.Name.Value
		input, isSet := inputs[varName]
		varValue, err := getVariableValue(schema, defAST, input, isSet)
		if err != nil {
			return values, err
		}
		values[varName] = varValue
	}
	return values, nil
}

// newNullValue returns an explicit null, the value of a null literal.
func newNullValue() *ast.NullValue {
	return ast.NewNullValue(&ast.NullValue{})
}

// isNullValue tells whether value is an explicit null (*ast.NullValue): a null
// literal, or a null given in variables and already coerced (e.g. a literal
// that PlanCache's normalization turned into a variable).
func isNullValue(value any) bool {
	_, isNull := value.(*ast.NullValue)
	return isNull
}

// Prepares an object map of argument values given a list of argument
// definitions and list of argument AST nodes.
//
// The values are the resolvers': an argument, input object field or list item
// given null is nil, with its key present; one not given has its default, or
// no key.
func getArgumentValues(
	argDefs []*Argument, argASTs []*ast.Argument,
	variableValues map[string]any) map[string]any {

	argASTMap := map[string]*ast.Argument{}
	for _, argAST := range argASTs {
		if argAST.Name != nil {
			argASTMap[argAST.Name.Value] = argAST
		}
	}
	results := map[string]any{}
	for _, argDef := range argDefs {
		var (
			tmp   any
			value ast.Value
		)
		if tmpValue, ok := argASTMap[argDef.PrivateName]; ok {
			value = tmpValue.Value
		}
		if tmp = valueFromAST(value, argDef.Type, variableValues); isNullish(tmp) {
			tmp = argDef.DefaultValue
		}
		if !isNullish(tmp) {
			results[argDef.PrivateName] = nullsToNil(tmp)
		}
	}
	return results
}

// nullsToNil returns value with its explicit nulls (*ast.NullValue, the
// execution's own) replaced by nil, as resolvers get them: in input objects
// with the key present, in lists as items. Maps and lists without one are
// returned as they are, the others are copied: variable values are shared.
func nullsToNil(value any) any {
	if !hasNullValue(value) {
		return value
	}
	switch value := value.(type) {
	case *ast.NullValue:
		return nil
	case map[string]any:
		m := make(map[string]any, len(value))
		for k, item := range value {
			m[k] = nullsToNil(item)
		}
		return m
	case []any:
		l := make([]any, len(value))
		for i, item := range value {
			l[i] = nullsToNil(item)
		}
		return l
	}
	return value
}

// hasNullValue tells whether value is, or contains, an explicit null.
func hasNullValue(value any) bool {
	switch value := value.(type) {
	case *ast.NullValue:
		return true
	case map[string]any:
		for _, item := range value {
			if hasNullValue(item) {
				return true
			}
		}
	case []any:
		return slices.ContainsFunc(value, hasNullValue)
	}
	return false
}

// Given a variable definition, and any value of input, return a value which
// adheres to the variable definition, or throw an error. isSet tells whether
// the input was given at all: a variable not given gets its default.
func getVariableValue(schema Schema, definitionAST *ast.VariableDefinition, input any, isSet bool) (any, error) {
	ttype, err := typeFromAST(schema, definitionAST.Type)
	if err != nil {
		return nil, err
	}
	variable := definitionAST.Variable

	if ttype == nil || !IsInputType(ttype) {
		return "", gqlerrors.NewError(
			fmt.Sprintf(`Variable "$%v" expected value of type `+
				`"%v" which cannot be used as an input type.`, variable.Name.Value, printer.Print(definitionAST.Type)),
			[]ast.Node{definitionAST},
			"",
			nil,
			[]int{},
			nil,
		)
	}

	if isNullValue(input) {
		input = nil
	}
	if !isSet && definitionAST.DefaultValue != nil {
		return valueFromAST(definitionAST.DefaultValue, ttype, nil), nil
	}
	isValid, messages := isValidInputValue(input, ttype)
	if isValid {
		if !isSet {
			return nil, nil
		}
		return coerceValue(ttype, input), nil
	}
	if isNullish(input) {
		return "", gqlerrors.NewError(
			fmt.Sprintf(`Variable "$%v" of required type `+
				`"%v" was not provided.`, variable.Name.Value, printer.Print(definitionAST.Type)),
			[]ast.Node{definitionAST},
			"",
			nil,
			[]int{},
			nil,
		)
	}
	// convert input interface into string for error message
	bts, _ := json.Marshal(input)
	var (
		inputStr = string(bts)
		msg      string
	)
	if len(messages) > 0 {
		msg = "\n" + strings.Join(messages, "\n")
	}

	return "", gqlerrors.NewError(
		fmt.Sprintf(`Variable "$%v" got invalid value `+
			`%v.%v`, variable.Name.Value, inputStr, msg),
		[]ast.Node{definitionAST},
		"",
		nil,
		[]int{},
		nil,
	)
}

// Given a type and any value, return a runtime value coerced to match the type.
//
// The value is given (callers handle a value not given): null is an explicit
// null, *ast.NullValue, as a null literal gives. An input object field not
// given gets its default, or is left out.
func coerceValue(ttype Input, value any) any {
	if isNullValue(value) || isNullish(value) {
		return newNullValue()
	}
	switch ttype := ttype.(type) {
	case *NonNull:
		return coerceValue(ttype.OfType, value)
	case *List:
		var values = []any{}
		valType := reflect.ValueOf(value)
		if valType.Kind() == reflect.Slice {
			for i := range valType.Len() {
				values = append(values, coerceValue(ttype.OfType, valType.Index(i).Interface()))
			}
			return values
		}
		return append(values, coerceValue(ttype.OfType, value))
	case *InputObject:
		var obj = map[string]any{}
		valueMap, _ := value.(map[string]any)
		for name, field := range ttype.Fields() {
			if fieldValue, isSet := valueMap[name]; isSet {
				if fieldValue = coerceValue(field.Type, fieldValue); fieldValue != nil {
					obj[name] = fieldValue
				}
			} else if !isNullish(field.DefaultValue) {
				obj[name] = field.DefaultValue
			}
		}
		return obj
	case *Scalar:
		if parsed := ttype.ParseValue(value); !isNullish(parsed) {
			return parsed
		}
	case *Enum:
		if parsed := ttype.ParseValue(value); !isNullish(parsed) {
			return parsed
		}
	}

	return nil
}

// graphql-js/src/utilities.js`
// TODO: figure out where to organize utils
// TODO: change to *Schema
func typeFromAST(schema Schema, inputTypeAST ast.Type) (Type, error) {
	switch inputTypeAST := inputTypeAST.(type) {
	case *ast.List:
		innerType, err := typeFromAST(schema, inputTypeAST.Type)
		if err != nil {
			return nil, err
		}
		return NewList(innerType), nil
	case *ast.NonNull:
		innerType, err := typeFromAST(schema, inputTypeAST.Type)
		if err != nil {
			return nil, err
		}
		return NewNonNull(innerType), nil
	case *ast.Named:
		nameValue := ""
		if inputTypeAST.Name != nil {
			nameValue = inputTypeAST.Name.Value
		}
		ttype := schema.Type(nameValue)
		return ttype, nil
	default:
		return nil, invariant(inputTypeAST.GetKind() == kinds.Named, "Must be a named type.")
	}
}

// isValidInputValue alias isValidJSValue
// Given a value and a GraphQL type, determine if the value will be
// accepted for that type. This is primarily useful for validating the
// runtime values of query variables.
func isValidInputValue(value any, ttype Input) (bool, []string) {
	if isNullValue(value) || isNullish(value) {
		if ttype, ok := ttype.(*NonNull); ok {
			if ttype.OfType.Name() != "" {
				return false, []string{fmt.Sprintf(`Expected "%v!", found null.`, ttype.OfType.Name())}
			}
			return false, []string{"Expected non-null value, found null."}
		}
		return true, nil
	}
	switch ttype := ttype.(type) {
	case *NonNull:
		return isValidInputValue(value, ttype.OfType)
	case *List:
		valType := reflect.ValueOf(value)
		if valType.Kind() == reflect.Pointer {
			valType = valType.Elem()
		}
		if valType.Kind() == reflect.Slice {
			messagesReduce := []string{}
			for i := 0; i < valType.Len(); i++ {
				val := valType.Index(i).Interface()
				_, messages := isValidInputValue(val, ttype.OfType)
				for idx, message := range messages {
					messagesReduce = append(messagesReduce, fmt.Sprintf(`In element #%v: %v`, idx+1, message))
				}
			}
			return (len(messagesReduce) == 0), messagesReduce
		}
		return isValidInputValue(value, ttype.OfType)

	case *InputObject:
		messagesReduce := []string{}

		valueMap, ok := value.(map[string]any)
		if !ok {
			return false, []string{fmt.Sprintf(`Expected "%v", found not an object.`, ttype.Name())}
		}
		fields := ttype.Fields()

		// to ensure stable order of field evaluation
		fieldNames := []string{}
		valueMapFieldNames := []string{}

		for fieldName := range fields {
			fieldNames = append(fieldNames, fieldName)
		}
		sort.Strings(fieldNames)

		for fieldName := range valueMap {
			valueMapFieldNames = append(valueMapFieldNames, fieldName)
		}
		sort.Strings(valueMapFieldNames)

		// Ensure every provided field is defined.
		for _, fieldName := range valueMapFieldNames {
			if _, ok := fields[fieldName]; !ok {
				messagesReduce = append(messagesReduce, fmt.Sprintf(`In field "%v": Unknown field.`, fieldName))
			}
		}

		// Ensure every defined field is valid.
		for _, fieldName := range fieldNames {
			fieldValue, given := valueMap[fieldName]
			if !given && fields[fieldName].DefaultValue != nil {
				// Not given, it gets its default: optional even if non-null.
				continue
			}
			_, messages := isValidInputValue(fieldValue, fields[fieldName].Type)
			for _, message := range messages {
				messagesReduce = append(messagesReduce, fmt.Sprintf(`In field "%v": %v`, fieldName, message))
			}
		}
		return (len(messagesReduce) == 0), messagesReduce
	case *Scalar:
		if parsedVal := ttype.ParseValue(value); isNullish(parsedVal) {
			return false, []string{fmt.Sprintf(`Expected type "%v", found "%v".`, ttype.Name(), value)}
		}
	case *Enum:
		if parsedVal := ttype.ParseValue(value); isNullish(parsedVal) {
			return false, []string{fmt.Sprintf(`Expected type "%v", found "%v".`, ttype.Name(), value)}
		}
	}

	return true, nil
}

// Returns true if a value is null, undefined, or NaN.
func isNullish(src any) bool {
	if src == nil {
		return true
	}
	value := reflect.ValueOf(src)
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return true
		}
		value = value.Elem()
	}
	switch value.Kind() {
	case reflect.String:
		// if src is ptr type and len(string)=0, it returns false
		if !value.IsValid() {
			return true
		}
	case reflect.Float32, reflect.Float64:
		return math.IsNaN(float64(value.Float()))
	}
	return false
}

// Returns true if src is a slice or an array
func isIterable(src any) bool {
	if src == nil {
		return false
	}
	t := reflect.TypeOf(src)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Kind() == reflect.Slice || t.Kind() == reflect.Array
}

/**
 * Produces a value given a GraphQL Value AST.
 *
 * A GraphQL type must be provided, which will be used to interpret different
 * GraphQL Value literals.
 *
 * | GraphQL Value        | JSON Value    |
 * | -------------------- | ------------- |
 * | Input Object         | Object        |
 * | List                 | Array         |
 * | Boolean              | Boolean       |
 * | String / Enum Value  | String        |
 * | Int / Float          | Number        |
 *
 */
func valueFromAST(valueAST ast.Value, ttype Input, variables map[string]any) any {
	if valueAST == nil {
		return nil
	}
	// precedence: value > type
	switch valueAST := valueAST.(type) {
	case *ast.Variable:
		if valueAST.Name == nil || variables == nil {
			return nil
		}
		// Note: we're not doing any checking that this variable is correct. We're
		// assuming that this query has been validated and the variable usage here
		// is of the correct type.
		value := variables[valueAST.Name.Value]
		// Validation lets a nullable variable with a default be used for a
		// non-null type; given null, it is an execution error (spec: Coercing
		// Field Arguments, Input Objects and Non-Null input coercion). Raised as
		// a field error by the executor.
		if _, isNonNull := ttype.(*NonNull); isNonNull && isNullValue(value) {
			panic(gqlerrors.NewError(
				fmt.Sprintf(`Variable "$%v" used for non-null type "%v" must not be null.`, valueAST.Name.Value, ttype),
				[]ast.Node{valueAST}, "", nil, []int{}, nil,
			))
		}
		return value
	case *ast.NullValue:
		return valueAST
	}
	switch ttype := ttype.(type) {
	case *NonNull:
		return valueFromAST(valueAST, ttype.OfType, variables)
	case *List:
		values := []any{}
		if valueAST, ok := valueAST.(*ast.ListValue); ok {
			for _, itemAST := range valueAST.Values {
				item := valueFromAST(itemAST, ttype.OfType, variables)
				if item == nil {
					// A variable not given is null in a list.
					item = newNullValue()
				}
				values = append(values, item)
			}
			return values
		}
		return append(values, valueFromAST(valueAST, ttype.OfType, variables))
	case *InputObject:
		var (
			ok bool
			ov *ast.ObjectValue
			of *ast.ObjectField
		)
		if ov, ok = valueAST.(*ast.ObjectValue); !ok {
			return nil
		}
		fieldASTs := map[string]*ast.ObjectField{}
		for _, of = range ov.Fields {
			if of == nil || of.Name == nil {
				continue
			}
			fieldASTs[of.Name.Value] = of
		}
		obj := map[string]any{}
		for name, field := range ttype.Fields() {
			var value any
			if of, ok = fieldASTs[name]; ok {
				value = valueFromAST(of.Value, field.Type, variables)
			}
			if value == nil {
				// Not given, or given a variable not given.
				value = field.DefaultValue
			}
			if !isNullish(value) {
				obj[name] = value
			}
		}
		return obj
	case *Scalar:
		return ttype.ParseLiteral(valueAST)
	case *Enum:
		return ttype.ParseLiteral(valueAST)
	}

	return nil
}

func invariant(condition bool, message string) error {
	if !condition {
		return gqlerrors.NewFormattedError(message)
	}
	return nil
}

func invariantf(condition bool, format string, a ...any) error {
	if !condition {
		return gqlerrors.NewFormattedError(fmt.Sprintf(format, a...))
	}
	return nil
}

// resolverVariableValues returns the coerced variable values as resolvers get
// them (ResolveInfo.VariableValues): a variable given null is nil, one not
// given has no key.
func resolverVariableValues(variableValues map[string]any) map[string]any {
	values := make(map[string]any, len(variableValues))
	for name, value := range variableValues {
		if value != nil {
			values[name] = nullsToNil(value)
		}
	}
	return values
}
