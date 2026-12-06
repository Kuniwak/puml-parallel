package obligationir

import "github.com/Kuniwak/puml-parallel/v14/csdf/jsonstrict"

// ReadLivelockFree reads raw as the JSON of a LivelockFree. A field this
// release does not know is refused rather than dropped: it would be an IR
// of another version, whose meaning it does not read.
func ReadLivelockFree(raw []byte) (LivelockFree, error) {
	var ir LivelockFree
	if err := jsonstrict.Decode(raw, &ir); err != nil {
		return LivelockFree{}, err
	}
	return ir, nil
}
