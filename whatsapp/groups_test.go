package whatsapp

import "testing"

func TestParsePhoneOrJID(t *testing.T) {
	ok := map[string]string{
		"+49 151 12345678": "4915112345678@s.whatsapp.net",
		"0049151 12345678": "4915112345678@s.whatsapp.net",
		"4915112345678@s.whatsapp.net": "4915112345678@s.whatsapp.net",
		"+1 (202) 555-0123": "12025550123@s.whatsapp.net",
	}
	for in, want := range ok {
		j, err := ParsePhoneOrJID(in)
		if err != nil || j.String() != want {
			t.Errorf("%q -> %v, %v; want %s", in, j, err, want)
		}
	}
	for _, bad := range []string{"0151 12345678", "+49 12"} {
		if _, err := ParsePhoneOrJID(bad); err == nil {
			t.Errorf("%q should fail", bad)
		}
	}
}
