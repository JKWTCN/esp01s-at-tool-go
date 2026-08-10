package main

import "testing"

func TestRedactSecrets(t *testing.T) {
	tests := []string{
		`AT+CWJAP_CUR="Office","secret123"`,
		`AT+CWJAP_DEF="Office","secret123"`,
		`AT+CWSAP_CUR="ESP01S","secret123",6,3`,
		`AT+CWSAP_DEF="ESP01S","secret123",6,3`,
	}
	for _, input := range tests {
		output := RedactSecrets(input)
		if output == input || containsText(output, "secret123") {
			t.Fatalf("密码未脱敏：%q", output)
		}
		if !containsText(output, "******") {
			t.Fatalf("缺少脱敏标记：%q", output)
		}
	}
}

func TestAtEscape(t *testing.T) {
	got := atEscape(`a,b\"c`)
	want := `a\,b\\\"c`
	if got != want {
		t.Fatalf("atEscape() = %q, want %q", got, want)
	}
}

func TestResponseDetection(t *testing.T) {
	if !containsTerminator("AT\r\n\r\nOK\r\n") {
		t.Fatal("未识别 OK 终止符")
	}
	if !isSuccessfulResponse("SEND OK\r\n") {
		t.Fatal("未识别 SEND OK")
	}
	if isSuccessfulResponse("ERROR\r\n") {
		t.Fatal("错误地把 ERROR 识别为成功")
	}
}

func containsText(text, part string) bool {
	for index := 0; index+len(part) <= len(text); index++ {
		if text[index:index+len(part)] == part {
			return true
		}
	}
	return false
}
