package utils

import (
	"encoding/json"
	"fmt"
)

func DebugPrettyJSON(prefix string, obj any) {
	pretty, _ := json.MarshalIndent(obj, "", " ")
	fmt.Printf("\n%s | %s\n", string(pretty), prefix)
}
