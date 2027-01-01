package report

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"time"
)

func WriteJSON[T any](w io.Writer, result Envelope[T]) error {
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")
	return encoder.Encode(result)
}

func WriteText[T any](
	w io.Writer,
	result Envelope[T],
	renderData func(io.Writer, T) error,
) error {
	var buf bytes.Buffer

	fmt.Fprintf(&buf, "Tool:       %s\n", result.Tool)
	fmt.Fprintf(&buf, "Version:    %s\n", result.ToolVersion)
	fmt.Fprintf(&buf, "Schema:     %s\n", result.SchemaVersion)
	fmt.Fprintf(&buf, "Observed:   %s\n",
		result.ObservedAt.UTC().Format(time.RFC3339Nano))
	fmt.Fprintf(&buf, "Status:     %s\n", result.Status)

	if result.Data != nil {
		if renderData == nil {
			return fmt.Errorf("missing payload renderer")
		}

		fmt.Fprintln(&buf)

		if err := renderData(&buf, *result.Data); err != nil {
			return err
		}
	}

	if len(result.Issues) > 0 {
		fmt.Fprintln(&buf)
		fmt.Fprintln(&buf, "Issues:")

		for _, issue := range result.Issues {
			if issue.Field != "" {
				fmt.Fprintf(&buf, "  [%s] %s: %s\n",
					issue.Code, issue.Field, issue.Message)
			} else {
				fmt.Fprintf(&buf, "  [%s] %s\n",
					issue.Code, issue.Message)
			}
		}
	}

	_, err := io.Copy(w, &buf)
	return err
}
