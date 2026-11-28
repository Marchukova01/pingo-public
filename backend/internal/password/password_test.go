package password

import "testing"

func TestHashAndVerify(t *testing.T) {
	first, err := Hash("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	second, err := Hash("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	if first == second || !Verify("correct horse battery staple", first) || Verify("wrong", first) || Verify("correct horse battery staple", "invalid") {
		t.Fatal("password hashes are not salted or verification failed")
	}
}
