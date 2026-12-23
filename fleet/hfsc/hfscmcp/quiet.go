package hfscmcp

// discard ends a best-effort step (closing a read handle or a broker session, a progress
// notification) whose error cannot change the request's outcome.
func discard(err error) {
	if err != nil {
		return
	}
}

// The export modes, and the JSON Schema string type.
const (
	exportImage  = "image"
	exportAudio  = "audio"
	schemaString = "string"
	schemaType   = "type"
)
