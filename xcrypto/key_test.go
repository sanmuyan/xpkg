package xcrypto

import "testing"

func TestComparePasswordHash(t *testing.T) {
	password := "my-password"
	password2 := "new-password"
	salt := []byte("xxx@gmail.com")

	kdfHash := GenPasswordKDFHash([]byte(password), salt)
	kdfHash2 := GenPasswordKDFHash([]byte(password), salt)
	if !ComparePasswordHash(kdfHash, kdfHash2) {
		t.Fatalf("not expected")
	}

	kdfHash3 := GenPasswordKDFHash([]byte(password2), salt)
	if ComparePasswordHash(kdfHash, kdfHash3) {
		t.Fatalf("not expected")
	}

	hkdfHash, err := GenPasswordHKDFHash([]byte(password), salt, "test")
	if err != nil {
		t.Fatalf("GenPasswordHKDFHash error: %v", err)
	}
	hkdfHash2, err := GenPasswordHKDFHash([]byte(password), salt, "test")
	if err != nil {
		t.Fatalf("GenPasswordHKDFHash error: %v", err)
	}
	if !ComparePasswordHash(hkdfHash, hkdfHash2) {
		t.Fatalf("not expected")
	}
	hkdfHash3, err := GenPasswordHKDFHash([]byte(password2), salt, "test")
	if err != nil {
		t.Fatalf("GenPasswordHKDFHash error: %v", err)
	}
	if ComparePasswordHash(hkdfHash, hkdfHash3) {
		t.Fatalf("not expected")
	}

}

func TestGenDeriveKey(t *testing.T) {
	GenDeriveKey([]byte("test"), []byte("test"), WithKeyIterations(1000000))
}
