package browser

import (
	"context"
	"encoding/json"
	"fmt"
)

// ComputedStyles reads each named CSS property's computed value for the
// elements stamped with the given data-sightmap-ids (from the extraction just
// before): id -> property -> value. Properties are CSS (kebab-case) names. The
// top document's ids are read in one round trip; an id in a child frame is read
// in that frame. An id whose element is gone is left out.
func ComputedStyles(ctx context.Context, conn *CDPConn, ids, props []string) (map[string]map[string]string, error) {
	out := map[string]map[string]string{}
	if len(ids) == 0 || len(props) == 0 {
		return out, nil
	}
	propsJSON, _ := json.Marshal(props)
	call := func(ids []string) string {
		idsJSON, _ := json.Marshal(ids)
		return actionsJS + fmt.Sprintf("\n__smComputedStyles(%s, %s)", idsJSON, propsJSON)
	}
	var top []string
	for _, id := range ids {
		if idFramePrefix(id) == 0 {
			top = append(top, id)
			continue
		}
		raw, _, err := evalForID(ctx, conn, id, call([]string{id}))
		if err != nil {
			continue // the frame went away since the extraction
		}
		if err := mergeStyles(out, raw); err != nil {
			return nil, err
		}
	}
	if len(top) > 0 {
		raw, err := EvalJSON(ctx, conn, call(top))
		if err != nil {
			return nil, fmt.Errorf("computed styles: %w", err)
		}
		if err := mergeStyles(out, raw); err != nil {
			return nil, err
		}
	}
	return out, nil
}

func mergeStyles(into map[string]map[string]string, raw json.RawMessage) error {
	var got map[string]map[string]string
	if err := json.Unmarshal(raw, &got); err != nil {
		return fmt.Errorf("computed styles: %w", err)
	}
	for id, s := range got {
		into[id] = s
	}
	return nil
}
