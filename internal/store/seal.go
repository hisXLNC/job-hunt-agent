package store

import (
	"bufio"
	"bytes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"io"
	"os"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

// A password on the saved copies. A copy goes to a cloud folder or a drive,
// where Windows' own protection for the person's account doesn't reach. With
// a password it is sealed: nobody opens it without the password, and nobody
// can change a letter of it unnoticed.
//
// The file starts with what is needed to work the key out again from the
// password (Argon2id, a random salt), so any computer with Job Hunt opens it
// for whoever knows the password. The text follows in pieces of 64 KB, each
// sealed with XChaCha20-Poly1305 and numbered, the last one marked.

const (
	sealMagic  = "JOBHUNT SEALED 1"
	sealPiece  = 64 << 10
	saltLen    = 16
	headLen    = len(sealMagic) + saltLen + 4 + 4 + 1 + sealPrefix
	sealPrefix = chacha20poly1305.NonceSizeX - 5 // the rest of a nonce is the piece's number and whether it is the last
)

var (
	// ErrSealed is a copy that needs its password.
	ErrSealed = errors.New("That copy has a password. Type it to open the copy.")
	// ErrPassword is the wrong one.
	ErrPassword = errors.New("That is not the password of this copy.")
	errDamaged  = errors.New("that copy is damaged and can't be put back")
)

// Seal is the key copies are sealed with. It is kept in the settings, where
// the key itself is locked like every other (secretFields).
type Seal struct {
	On     bool   `json:"on"`
	Salt   []byte `json:"salt,omitempty"`
	Time   uint32 `json:"time,omitempty"`
	Memory uint32 `json:"memory,omitempty"` // in KB
	Lanes  uint8  `json:"lanes,omitempty"`
	Key    string `json:"key,omitempty"`
}

const sealKey = "copyseal"

// NewSeal works a key out of a password.
func NewSeal(password string) Seal {
	s := Seal{On: true, Salt: make([]byte, saltLen), Time: 3, Memory: 64 << 10, Lanes: 4}
	rand.Read(s.Salt)
	s.Key = s.keyOf(password)
	return s
}

func (s Seal) keyOf(password string) string {
	return hex.EncodeToString(argon2.IDKey([]byte(password), s.Salt, s.Time, s.Memory, s.Lanes, chacha20poly1305.KeySize))
}

// Is says whether this is the seal's password.
func (s Seal) Is(password string) bool { return s.Key != "" && s.keyOf(password) == s.Key }

// Opens says whether the copy at path was sealed with this very key.
func (s Seal) Opens(path string) bool {
	h, err := readHead(path)
	return err == nil && s.Key != "" && bytes.Equal(h.Salt, s.Salt)
}

// With is the seal a sealed copy was made with, worked out from its password
// and the start of the file. A wrong password shows when the copy is opened.
func With(path, password string) (Seal, error) {
	h, err := readHead(path)
	if err != nil {
		return Seal{}, err
	}
	h.On, h.Key = true, h.keyOf(password)
	return h.Seal, nil
}

// CopySeal is how copies are sealed now; not On when they aren't.
func (s *Store) CopySeal() Seal {
	var v Seal
	s.Get(sealKey, &v)
	return v
}

// SetCopySeal changes it.
func (s *Store) SetCopySeal(v Seal) error { return s.Set(sealKey, v) }

type sealHead struct {
	Seal
	raw    []byte
	prefix []byte
}

func (h sealHead) aead() (cipher.AEAD, error) {
	key, err := hex.DecodeString(h.Key)
	if err != nil || len(key) != chacha20poly1305.KeySize {
		return nil, ErrSealed
	}
	return chacha20poly1305.NewX(key)
}

func (h sealHead) nonce(piece uint32, last bool) []byte {
	n := append([]byte(nil), h.prefix...)
	n = binary.BigEndian.AppendUint32(n, piece)
	if last {
		return append(n, 1)
	}
	return append(n, 0)
}

func parseHead(b []byte) (sealHead, error) {
	var h sealHead
	if len(b) != headLen || string(b[:len(sealMagic)]) != sealMagic {
		return h, errDamaged
	}
	h.raw = b
	b = b[len(sealMagic):]
	h.Salt, b = b[:saltLen], b[saltLen:]
	h.Time, h.Memory, h.Lanes = binary.BigEndian.Uint32(b), binary.BigEndian.Uint32(b[4:]), b[8]
	h.prefix = b[9:]
	// A file made by somebody else can't have this computer work for hours.
	if h.Time < 1 || h.Time > 10 || h.Memory < 8<<10 || h.Memory > 512<<10 || h.Lanes < 1 || h.Lanes > 16 {
		return h, errDamaged
	}
	return h, nil
}

func readHead(path string) (sealHead, error) {
	f, err := os.Open(path)
	if err != nil {
		return sealHead{}, err
	}
	defer f.Close()
	b := make([]byte, headLen)
	if _, err := io.ReadFull(f, b); err != nil {
		return sealHead{}, errDamaged
	}
	return parseHead(b)
}

// Sealed says whether a copy has a password.
func Sealed(path string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	b := make([]byte, len(sealMagic))
	_, err = io.ReadFull(f, b)
	return err == nil && string(b) == sealMagic
}

// whole writes a file through write, beside its place first, and puts it
// there only when it is whole.
func whole(dst string, write func(*os.File) error) error {
	part := dst + ".part"
	f, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	err = write(f)
	if err == nil {
		err = f.Sync()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(part, dst)
	}
	if err != nil {
		os.Remove(part)
	}
	return err
}

// SealFile writes src, sealed, to dst.
func SealFile(src, dst string, s Seal) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	raw := append([]byte(sealMagic), s.Salt...)
	raw = binary.BigEndian.AppendUint32(raw, s.Time)
	raw = binary.BigEndian.AppendUint32(raw, s.Memory)
	raw = append(raw, s.Lanes)
	prefix := make([]byte, sealPrefix)
	rand.Read(prefix)
	h, err := parseHead(append(raw, prefix...))
	if err != nil {
		return err
	}
	h.Key = s.Key
	a, err := h.aead()
	if err != nil {
		return err
	}
	return whole(dst, func(out *os.File) error {
		if _, err := out.Write(h.raw); err != nil {
			return err
		}
		return pieces(in, sealPiece, func(piece uint32, b []byte, last bool) error {
			_, err := out.Write(a.Seal(nil, h.nonce(piece, last), b, h.raw))
			return err
		})
	})
}

// OpenFile writes the copy sealed in src, opened, to dst.
func OpenFile(src, dst string, s Seal) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	b := make([]byte, headLen)
	if _, err := io.ReadFull(in, b); err != nil {
		return errDamaged
	}
	h, err := parseHead(b)
	if err != nil {
		return err
	}
	h.Key = s.Key
	a, err := h.aead()
	if err != nil {
		return err
	}
	return whole(dst, func(out *os.File) error {
		return pieces(in, sealPiece+a.Overhead(), func(piece uint32, b []byte, last bool) error {
			clear, err := a.Open(nil, h.nonce(piece, last), b, h.raw)
			if err != nil {
				if piece == 0 {
					return ErrPassword
				}
				return errDamaged
			}
			_, err = out.Write(clear)
			return err
		})
	})
}

// pieces hands r over in pieces of size, saying which is the last.
func pieces(r io.Reader, size int, do func(piece uint32, b []byte, last bool) error) error {
	br := bufio.NewReaderSize(r, size+1)
	for n := uint32(0); ; n++ {
		b := make([]byte, size)
		got, err := io.ReadFull(br, b)
		if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
			return err
		}
		_, perr := br.Peek(1)
		last := perr == io.EOF
		if perr != nil && !last {
			return perr
		}
		if err := do(n, b[:got], last); err != nil || last {
			return err
		}
		if n == 1<<32-1 {
			return errors.New("too large")
		}
	}
}
