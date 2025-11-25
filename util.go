package main

import (
	"crypto/md5"
	"encoding/binary"
	"encoding/hex"
)

// 前端固定的盐
const fixedSalt = "token_20230313000136kwyktxb0tgspm00yo5"

// MD5 对应 JavaScript 的 md5(e, x) 函数
// e: 输入字符串
// x: 模式参数，32 表示返回完整的 32 字符 MD5，否则返回 16 字符（前两个 word）
func MD5(input string, mode int) string {
	sum := md5.Sum([]byte(input))

	// 将 MD5 哈希结果转换为 4 个 uint32（按 LittleEndian）
	a := binary.LittleEndian.Uint32(sum[0:4])
	b := binary.LittleEndian.Uint32(sum[4:8])
	c := binary.LittleEndian.Uint32(sum[8:12])
	d := binary.LittleEndian.Uint32(sum[12:16])

	// 对应 JavaScript: return 32 == x ? (w(c) + w(a) + w(b) + w(d)).toLowerCase() : (w(b) + w(c)).toLowerCase()
	if mode == 32 {
		return writeWord(c) + writeWord(a) + writeWord(b) + writeWord(d)
	}
	return writeWord(b) + writeWord(c)
}

// GenerateToken 根据 taskID 生成与前端一致的 16 位 token
func GenerateToken(taskID string) string {
	return MD5(taskID+fixedSalt, 16)
}

// writeWord 对应 js 中的 w()，输出小写 8 位 16 进制
func writeWord(w uint32) string {
	// 将 uint32 按 LittleEndian 转换为 4 字节，然后转为 16 进制
	var buf [4]byte
	binary.LittleEndian.PutUint32(buf[:], w)
	return hex.EncodeToString(buf[:])
}
