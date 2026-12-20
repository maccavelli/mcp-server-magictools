package handshake

import "testing"

func FuzzHello(f *testing.F) {
	f.Add([]byte(`{"jsonrpc":"2.0","id":1,"method":"hfsc.hello","params":{}}`))
	proto := HFSCProtocol() // one broker, one dummy key, as in production
	f.Fuzz(func(t *testing.T, body []byte) {
		m := NewMachine(proto, nil, nil)
		m.Accept(m.now())
		_, _, _ = m.Frame(m.now(), body)
	})
}

func FuzzAuth(f *testing.F) {
	f.Add([]byte(`{"jsonrpc":"2.0","id":1,"method":"hfsc.auth","params":{"clientProof":"aa"}}`))
	proto := HFSCProtocol()
	f.Fuzz(func(t *testing.T, body []byte) {
		m := NewMachine(proto, nil, nil)
		m.Accept(m.now())
		m.state = stHello
		_, _, _ = m.Frame(m.now(), body)
	})
}
