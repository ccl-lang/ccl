package gdGenerator

import (
	"fmt"

	"github.com/ALiwoto/ssg/ssg/caseUtils"
)

func (c *GDScriptGenerationContext) prepareFieldNames(model *CCLModel) error {
	used := make(map[string]bool, len(model.Fields))
	for _, field := range model.Fields {
		name := caseUtils.ToSnakeCase(field.Name)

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
