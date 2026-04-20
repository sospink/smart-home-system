package auth

import "golang.org/x/crypto/bcrypt"

// HashPassword 负责把明文密码安全地转换为哈希值。
func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return "", err
	}

	return string(hashed), nil
}

// ComparePassword 负责比较明文密码与哈希密码是否匹配。
func ComparePassword(hashedPassword string, password string) bool {
	return bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(password),
	) == nil
}
