package gdGenerator

import (
	"fmt"
	"strings"

	"github.com/ALiwoto/ssg/ssg/caseUtils"
)

func (c *GDScriptGenerationContext) prepareFieldNames(model *CCLModel) error {
	counts := make(map[string]int, len(model.Fields))
	for _, field := range model.Fields {
		counts[caseUtils.ToSnakeCase(field.Name)]++
	}
	used := make(map[string]bool, len(model.Fields))
	for _, field := range model.Fields {
		name := caseUtils.ToSnakeCase(field.Name)
		if counts[name] > 1 {
			// Case-sensitive protocol identifiers must survive snake_case collisions.
			name = "field_" + field.Name
		}

		if strings.Contains(
			"|and|as|assert|await|break|breakpoint|class|class_name|const|continue|elif|else|enum|extends|false|for|func|if|in|is|match|not|null|or|pass|return|self|signal|static|super|true|var|void|while|int|float|bool|serialize_binary|deserialize_binary|serialize_json|deserialize_json|serialize_json_dict|deserialize_json_dict|has_field|set_field_present|clear_field_presence|",
			"|"+name+"|",
		) {
			name = "field_" + field.Name
		}

		if used[name] {
			return fmt.Errorf(
				"%s: fields produce the same GDScript identifier %q; rename one field",
				model.Name,
				name,
			)
		}
		used[name] = true
		c.FieldNames[field] = name
	}
	return nil
}
