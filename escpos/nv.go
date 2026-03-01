package escpos

const (
	gsParenNVUserMemory byte = 'C'
	gsParenNVGraphics   byte = 'L'
)

type NVUserMemoryOp struct {
	Function byte
	Mode     byte
	Payload  []byte
}

type NVGraphicsOp struct {
	Function byte
	Mode     byte
	KeyCode  uint16
	Payload  []byte
}

func GSParenC(payload ...byte) Cmd {
	return gsParenEnvelope(gsParenNVUserMemory, payload...)
}

func GSParenL(payload ...byte) Cmd {
	return gsParenEnvelope(gsParenNVGraphics, payload...)
}

func NVUserMemoryCommand(op NVUserMemoryOp) Cmd {
	payload := make([]byte, 2, 2+len(op.Payload))
	payload[0] = op.Function
	payload[1] = op.Mode
	payload = append(payload, op.Payload...)
	return GSParenC(payload...)
}

func NVGraphicsCommand(op NVGraphicsOp) Cmd {
	keyCodeL, keyCodeH := splitLE16(op.KeyCode)
	payload := make([]byte, 4, 4+len(op.Payload))
	payload[0] = op.Function
	payload[1] = op.Mode
	payload[2] = keyCodeL
	payload[3] = keyCodeH
	payload = append(payload, op.Payload...)
	return GSParenL(payload...)
}

func NVGraphicsByKey(function, mode byte, keyCode uint16, data []byte) Cmd {
	return NVGraphicsCommand(NVGraphicsOp{
		Function: function,
		Mode:     mode,
		KeyCode:  keyCode,
		Payload:  data,
	})
}

func gsParenEnvelope(family byte, payload ...byte) Cmd {
	paramLen := len(payload)
	cmd := make(Cmd, 0, 5+paramLen)
	cmd = append(cmd, GS, '(', family, byte(paramLen), byte(paramLen>>8))
	return append(cmd, payload...)
}
