package escpos

const (
	gsParenUserSetting byte = 'E'
	gsParenMemorySw    byte = 'M'
)

type UserSettingOp struct {
	Function byte
	Mode     byte
	Payload  []byte
}

func GSParenE(payload ...byte) Cmd {
	return gsParenEnvelope(gsParenUserSetting, payload...)
}

func GSParenM(payload ...byte) Cmd {
	return gsParenEnvelope(gsParenMemorySw, payload...)
}

func UserSettingCommand(op UserSettingOp) Cmd {
	payload := make([]byte, 2, 2+len(op.Payload))
	payload[0] = op.Function
	payload[1] = op.Mode
	payload = append(payload, op.Payload...)
	return GSParenE(payload...)
}

func MemorySwitchCommand(op UserSettingOp) Cmd {
	payload := make([]byte, 2, 2+len(op.Payload))
	payload[0] = op.Function
	payload[1] = op.Mode
	payload = append(payload, op.Payload...)
	return GSParenM(payload...)
}

func UserSettingRead(function, mode byte) Cmd {
	return UserSettingCommand(UserSettingOp{Function: function, Mode: mode})
}

func UserSettingWrite(function, mode byte, value []byte) Cmd {
	return UserSettingCommand(UserSettingOp{Function: function, Mode: mode, Payload: value})
}
