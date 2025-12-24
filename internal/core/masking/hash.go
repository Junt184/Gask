package masking

import (
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"hash"

	"github.com/hik/data-veil/pkg/core"
)

// HashStrategy 实现哈希脱敏算法
// 参数:
// - algo: 哈希算法类型 (md5, sha1, sha256) (string, default: "md5")
// - salt: 盐值 (string, default: "")
type HashStrategy struct{}

func NewHashStrategy() *HashStrategy {
	return &HashStrategy{}
}

func (s *HashStrategy) Type() core.MaskingType {
	return core.MaskHash
}

func (s *HashStrategy) Mask(input string, params map[string]interface{}) (string, error) {
	if input == "" {
		return "", nil
	}

	algo := getStringParam(params, "algo", "md5")
	salt := getStringParam(params, "salt", "")

	var h hash.Hash
	switch algo {
	case "sha1":
		h = sha1.New()
	case "sha256":
		h = sha256.New()
	case "md5":
		h = md5.New()
	default:
		h = md5.New()
	}

	h.Write([]byte(input + salt))
	return hex.EncodeToString(h.Sum(nil)), nil
}
