package mtls

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

func FormatProbe(res Result) string {
	var b strings.Builder
	if res.OK {
		fmt.Fprint(&b, T("结果: 成功\n", "result: ok\n"))
	} else {
		fmt.Fprint(&b, T("结果: 失败\n", "result: fail\n"))
		if res.ErrorClass != "" {
			fmt.Fprintf(&b, T("类别: %s\n", "category: %s\n"), res.ErrorClass)
		}
		if res.Error != "" {
			fmt.Fprintf(&b, T("错误: %s\n", "error: %s\n"), res.Error)
		}
	}
	fmt.Fprintf(&b, T("目标: %s\n", "target: %s\n"), res.Target)
	fmt.Fprintf(&b, T("耗时: %dms\n", "elapsed: %dms\n"), res.DurationMS)
	if res.TLSVersion != "" {
		fmt.Fprintf(&b, "TLS: %s  %s\n", res.TLSVersion, res.CipherSuite)
	}
	if res.ServerName != "" {
		fmt.Fprintf(&b, "SNI: %s\n", res.ServerName)
	}
	if res.ClientCert != nil {
		fmt.Fprint(&b, T("\n客户端证书:\n", "\nclient certificate:\n"))
		writeCert(&b, *res.ClientCert)
	}
	if len(res.PeerCerts) > 0 {
		fmt.Fprint(&b, T("\n服务端证书:\n", "\nserver certificate:\n"))
		writeCert(&b, res.PeerCerts[0])
		for i := 1; i < len(res.PeerCerts); i++ {
			fmt.Fprintf(&b, T("\n证书链[%d]:\n", "\ncertificate chain [%d]:\n"), i)
			writeCert(&b, res.PeerCerts[i])
		}
	}
	if res.HTTPStatus > 0 {
		fmt.Fprintf(&b, "\nHTTP: %d %s\n", res.HTTPStatus, res.HTTPProto)
	}
	return b.String()
}

func FormatInspect(res InspectResult) string {
	var b strings.Builder
	if res.OK {
		fmt.Fprint(&b, T("结果: 成功\n", "result: ok\n"))
	} else {
		fmt.Fprint(&b, T("结果: 失败\n", "result: fail\n"))
		if res.ErrorClass != "" {
			fmt.Fprintf(&b, T("类别: %s\n", "category: %s\n"), res.ErrorClass)
		}
		if res.Error != "" {
			fmt.Fprintf(&b, T("错误: %s\n", "error: %s\n"), res.Error)
		}
	}
	fmt.Fprintf(&b, T("私钥匹配: %s\n", "key match: %s\n"), boolCN(res.KeyOK))
	if res.ClientCert != nil || len(res.Chain) > 0 {
		fmt.Fprintf(&b, T("CA 校验: %s\n", "CA verification: %s\n"), boolCN(res.CAVerified))
	}
	if res.ClientCert != nil {
		fmt.Fprint(&b, T("\n客户端证书:\n", "\nclient certificate:\n"))
		writeCert(&b, *res.ClientCert)
	}
	for i := 1; i < len(res.Chain); i++ {
		fmt.Fprintf(&b, T("\n证书链[%d]:\n", "\ncertificate chain [%d]:\n"), i)
		writeCert(&b, res.Chain[i])
	}
	return b.String()
}

func FormatJSON(v any) (string, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return "", err
	}
	return string(b) + "\n", nil
}

func writeCert(b *strings.Builder, c CertInfo) {
	fmt.Fprintf(b, T("  主体: %s\n", "  subject: %s\n"), c.Subject)
	fmt.Fprintf(b, T("  颁发者: %s\n", "  issuer: %s\n"), c.Issuer)
	fmt.Fprintf(b, T("  序列号: %s\n", "  serial: %s\n"), c.Serial)
	fmt.Fprintf(b, T("  有效期: %s ~ %s\n", "  validity: %s ~ %s\n"), c.NotBefore.Format(time.RFC3339), c.NotAfter.Format(time.RFC3339))
	if c.Expired {
		fmt.Fprint(b, T("  状态: 已过期\n", "  status: expired\n"))
	} else if c.NotYetValid {
		fmt.Fprint(b, T("  状态: 尚未生效\n", "  status: not yet valid\n"))
	}
	if len(c.DNSNames) > 0 {
		fmt.Fprintf(b, "  DNS: %s\n", strings.Join(c.DNSNames, ", "))
	}
	if len(c.IPAddrs) > 0 {
		fmt.Fprintf(b, "  IP: %s\n", strings.Join(c.IPAddrs, ", "))
	}
	if c.IsCA {
		fmt.Fprint(b, T("  CA: 是\n", "  CA: yes\n"))
	}
}

func boolCN(v bool) string {
	if v {
		return T("是", "yes")
	}
	return T("否", "no")
}
