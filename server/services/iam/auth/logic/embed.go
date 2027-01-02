package logic

import _ "embed"

// passwordResetTemplate 内嵌密码重置邮件模板，随二进制发布。
//
//go:embed password_reset.html
var passwordResetTemplate string
