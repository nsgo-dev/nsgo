//go:build nsgo_lazy_woff

package brotli

import "sync"

/* Collection of static dictionary words. */
type dictionary struct {
	size_bits_by_length [32]byte
	offsets_by_length   [32]uint32
	data_size           uint
	data                []byte
}

const minDictionaryWordLength = 4

const maxDictionaryWordLength = 24

// DictionarySize is the byte length of the RFC 7932 static Brotli dictionary.
const DictionarySize = 122784

var (
	externalDictionaryMu sync.Mutex
	externalDictionary   []byte
	kBrotliDictionary    dictionary
)

// DictionaryBytes returns the loaded RFC 7932 static Brotli dictionary bytes,
// or nil if SetDictionary has not been called yet.
func DictionaryBytes() []byte {
	externalDictionaryMu.Lock()
	defer externalDictionaryMu.Unlock()
	return externalDictionary
}

// HasDictionary reports whether the RFC 7932 static Brotli dictionary has been
// loaded via SetDictionary.
func HasDictionary() bool {
	externalDictionaryMu.Lock()
	defer externalDictionaryMu.Unlock()
	return len(externalDictionary) == DictionarySize
}

// SetDictionary installs the RFC 7932 static Brotli dictionary bytes fetched on
// demand by the web loader when the first WOFF2 font loads.
func SetDictionary(data []byte) {
	if len(data) != DictionarySize {
		return
	}
	copied := make([]byte, len(data))
	copy(copied, data)
	externalDictionaryMu.Lock()
	externalDictionary = copied
	kBrotliDictionary = dictionary{
		[32]byte{
			0, 0, 0, 0, 10, 10, 11, 11,
			10, 10, 10, 10, 10, 9, 9, 8,
			7, 7, 8, 7, 7, 6, 6, 5,
			5, 0, 0, 0, 0, 0, 0, 0,
		},
		[32]uint32{
			0, 0, 0, 0, 0, 4096, 9216, 21504,
			35840, 44032, 53248, 63488, 74752, 87040, 93696, 100864,
			104704, 106752, 108928, 113536, 115968, 118528, 119872, 121280,
			122016, 122784, 122784, 122784, 122784, 122784, 122784, 122784,
		},
		DictionarySize,
		copied,
	}
	externalDictionaryMu.Unlock()
}

func getDictionary() *dictionary {
	externalDictionaryMu.Lock()
	defer externalDictionaryMu.Unlock()
	return &kBrotliDictionary
}
