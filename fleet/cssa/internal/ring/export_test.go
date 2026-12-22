package ring

// corrupt flips one body byte of the record at pos without updating its
// checksum: the test-only hook of row R2.
func (r *Ring) corrupt(pos uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e := r.find(pos); e != nil {
		b := append([]byte(nil), e.body...)
		if len(b) == 0 {
			b = []byte{0}
		}
		b[0] ^= 0xff
		e.body = b
	}
}

// setFormat rewrites the record's format version, as a newer writer would.
func (r *Ring) setFormat(pos uint64, f uint8) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if e := r.find(pos); e != nil {
		e.hdr.Format = f
		e.crc = e.checksum()
	}
}
