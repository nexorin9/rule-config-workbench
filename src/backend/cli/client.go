package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/urfave/cli/v2"
)

func Run(args []string) error {
	app := &cli.App{
		Name:  "rcw",
		Usage: "Rule Config Workbench CLI",
		Description: `医院医保规则可视化配置工作台 CLI 客户端。
供信息科工程师批量操作规则包、触发冲突检测、生成解释说明。

示例：
  rcw rules list --server http://localhost:8080
  rcw rules create rule.json --server http://localhost:8080
  rcw rules conflicts --output json
  rcw rules explain --drug A01 --diagnosis B01 --age 65 --gender male`,
		Commands: []*cli.Command{
			{
				Name:  "rules",
				Usage: "规则管理命令",
				Subcommands: []*cli.Command{
					{
						Name:  "list",
						Usage: "列出所有规则",
						Flags: []cli.Flag{
							&cli.IntFlag{Name: "limit", Value: 20, Usage: "每页数量"},
							&cli.IntFlag{Name: "offset", Value: 0, Usage: "偏移量"},
						},
						Action: func(c *cli.Context) error {
							limit := c.Int("limit")
							offset := c.Int("offset")
							server := getServer(c)
							url := fmt.Sprintf("%s/api/v1/rules?limit=%d&offset=%d", server, limit, offset)
							body, err := doGet(url)
							if err != nil {
								return err
							}
							return printOutput(body, c.String("output"))
						},
					},
					{
						Name:      "create",
						Usage:     "从 JSON 文件创建规则",
						ArgsUsage: "<rule.json>",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "output", Value: "json", Usage: "输出格式 (json/yaml/table)"},
						},
						Action: func(c *cli.Context) error {
							if c.Args().Len() < 1 {
								return fmt.Errorf("请提供规则 JSON 文件路径")
							}
							filePath := c.Args().Get(0)
							data, err := os.ReadFile(filePath)
							if err != nil {
								return fmt.Errorf("读取文件失败: %w", err)
							}
							server := getServer(c)
							url := fmt.Sprintf("%s/api/v1/rules", server)
							body, err := doPost(url, data)
							if err != nil {
								return err
							}
							return printOutput(body, c.String("output"))
						},
					},
					{
						Name:      "update",
						Usage:     "更新规则",
						ArgsUsage: "<rule_id> <rule.json>",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "output", Value: "json", Usage: "输出格式 (json/yaml/table)"},
						},
						Action: func(c *cli.Context) error {
							if c.Args().Len() < 2 {
								return fmt.Errorf("请提供规则 ID 和规则 JSON 文件路径")
							}
							ruleID := c.Args().Get(0)
							filePath := c.Args().Get(1)
							data, err := os.ReadFile(filePath)
							if err != nil {
								return fmt.Errorf("读取文件失败: %w", err)
							}
							server := getServer(c)
							url := fmt.Sprintf("%s/api/v1/rules/%s", server, ruleID)
							body, err := doPut(url, data)
							if err != nil {
								return err
							}
							return printOutput(body, c.String("output"))
						},
					},
					{
						Name:      "delete",
						Usage:     "删除规则",
						ArgsUsage: "<rule_id>",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "output", Value: "json", Usage: "输出格式 (json/yaml/table)"},
						},
						Action: func(c *cli.Context) error {
							if c.Args().Len() < 1 {
								return fmt.Errorf("请提供规则 ID")
							}
							ruleID := c.Args().Get(0)
							server := getServer(c)
							url := fmt.Sprintf("%s/api/v1/rules/%s", server, ruleID)
							body, err := doDelete(url)
							if err != nil {
								return err
							}
							return printOutput(body, c.String("output"))
						},
					},
					{
						Name:  "conflicts",
						Usage: "触发冲突检测并输出报告",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "severity", Usage: "按严重程度过滤 (high/medium/low)"},
							&cli.StringFlag{Name: "type", Usage: "按冲突类型过滤"},
							&cli.StringFlag{Name: "output", Value: "json", Usage: "输出格式 (json/yaml/table)"},
						},
						Action: func(c *cli.Context) error {
							server := getServer(c)
							url := fmt.Sprintf("%s/api/v1/rules/conflicts", server)
							if sev := c.String("severity"); sev != "" {
								url += "?severity=" + sev
							}
							if typ := c.String("type"); typ != "" {
								if strings.Contains(url, "?") {
									url += "&type=" + typ
								} else {
									url += "?type=" + typ
								}
							}
							body, err := doGet(url)
							if err != nil {
								return err
							}
							return printOutput(body, c.String("output"))
						},
					},
					{
						Name:  "explain",
						Usage: "查询规则解释（根据药品编码和患者信息反向推理）",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "drug", Required: true, Usage: "药品编码"},
							&cli.StringFlag{Name: "diagnosis", Required: true, Usage: "诊断编码"},
							&cli.IntFlag{Name: "age", Usage: "患者年龄"},
							&cli.StringFlag{Name: "gender", Usage: "患者性别 (male/female)"},
							&cli.StringFlag{Name: "province", Usage: "省份编码"},
							&cli.StringFlag{Name: "output", Value: "json", Usage: "输出格式 (json/yaml/table)"},
						},
						Action: func(c *cli.Context) error {
							req := map[string]any{
								"drug_code":     c.String("drug"),
								"diagnosis_code": c.String("diagnosis"),
							}
							if age := c.Int("age"); age > 0 {
								req["patient_age"] = age
							}
							if gender := c.String("gender"); gender != "" {
								req["patient_gender"] = gender
							}
							if province := c.String("province"); province != "" {
								req["province_code"] = province
							}
							data, err := json.Marshal(req)
							if err != nil {
								return fmt.Errorf("构造请求失败: %w", err)
							}
							server := getServer(c)
							url := fmt.Sprintf("%s/api/v1/rules/explain", server)
							body, err := doPost(url, data)
							if err != nil {
								return err
							}
							return printOutput(body, c.String("output"))
						},
					},
					{
						Name:      "import",
						Usage:     "导入规则包 JSON 文件",
						ArgsUsage: "<rule_package.json>",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "output", Value: "json", Usage: "输出格式 (json/yaml/table)"},
						},
						Action: func(c *cli.Context) error {
							if c.Args().Len() < 1 {
								return fmt.Errorf("请提供规则包 JSON 文件路径")
							}
							filePath := c.Args().Get(0)
							data, err := os.ReadFile(filePath)
							if err != nil {
								return fmt.Errorf("读取文件失败: %w", err)
							}
							server := getServer(c)
							url := fmt.Sprintf("%s/api/v1/rules/import", server)
							body, err := doPost(url, data)
							if err != nil {
								return err
							}
							return printOutput(body, c.String("output"))
						},
					},
					{
						Name:      "export",
						Usage:     "导出规则包到文件",
						ArgsUsage: "[output_file.json]",
						Flags: []cli.Flag{
							&cli.StringFlag{Name: "format", Value: "json", Usage: "导出格式 (json/yaml)"},
						},
						Action: func(c *cli.Context) error {
							server := getServer(c)
							format := c.String("format")
							url := fmt.Sprintf("%s/api/v1/rules/export?format=%s", server, format)
							body, err := doGet(url)
							if err != nil {
								return err
							}
							if c.Args().Len() >= 1 {
								outPath := c.Args().Get(0)
								if err := os.WriteFile(outPath, body, 0644); err != nil {
									return fmt.Errorf("写入文件失败: %w", err)
								}
								fmt.Printf("已导出到 %s\n", outPath)
							} else {
								return printOutput(body, "json")
							}
							return nil
						},
					},
				},
			},
			{
				Name:  "serve",
				Usage: "启动 API 服务（请使用后端主程序启动）",
				Flags: []cli.Flag{
					&cli.StringFlag{Name: "port", Value: "8080", Usage: "监听端口"},
				},
				Action: func(c *cli.Context) error {
					port := c.String("port")
					fmt.Printf("API 服务请使用后端主程序启动（docker-compose up 或 go run main.go）\n")
					fmt.Printf("提示：当前 CLI 不支持直接启动服务，请访问 http://localhost:%s\n", port)
					return nil
				},
			},
			{
				Name:  "health",
				Usage: "检查 API 服务健康状态",
				Action: func(c *cli.Context) error {
					server := getServer(c)
					url := fmt.Sprintf("%s/health", server)
					body, err := doGet(url)
					if err != nil {
						return err
					}
					fmt.Println(string(body))
					return nil
				},
			},
		},
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "server",
				Aliases: []string{"s"},
				Value:   "http://localhost:8080",
				Usage:   "API 服务器地址",
			},
		},
		UseShortOptionHandling: true,
		EnableBashCompletion:  true,
	}

	return app.Run(args)
}

func getServer(c *cli.Context) string {
	if s := c.String("server"); s != "" {
		return s
	}
	return "http://localhost:8080"
}

func apiKey() string {
	if key := os.Getenv("API_KEY"); key != "" {
		return key
	}
	return "dev-api-key"
}

func doGet(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", apiKey())
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func doPost(url string, data []byte) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", apiKey())
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func doPut(url string, data []byte) ([]byte, error) {
	req, err := http.NewRequest(http.MethodPut, url, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", apiKey())
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func doDelete(url string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodDelete, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-API-Key", apiKey())
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(body))
	}
	return body, nil
}

func printOutput(data []byte, format string) error {
	switch format {
	case "table":
		return printTable(data)
	case "yaml":
		var m map[string]any
		if err := json.Unmarshal(data, &m); err != nil {
			return fmt.Errorf("解析 JSON 失败: %w", err)
		}
		printMap(m, 0)
		return nil
	default:
		var buf bytes.Buffer
		json.Indent(&buf, data, "", "  ")
		fmt.Println(buf.String())
		return nil
	}
}

func printMap(m map[string]any, indent int) {
	prefix := strings.Repeat("  ", indent)
	for k, v := range m {
		switch val := v.(type) {
		case map[string]any:
			fmt.Printf("%s%s:\n", prefix, k)
			printMap(val, indent+1)
		case []any:
			fmt.Printf("%s%s:\n", prefix, k)
			for i, item := range val {
				fmt.Printf("%s  [%d] %v\n", prefix, i, item)
			}
		default:
			fmt.Printf("%s%s: %v\n", prefix, k, val)
		}
	}
}

func printTable(data []byte) error {
	var m map[string]any
	if err := json.Unmarshal(data, &m); err != nil {
		return fmt.Errorf("解析失败: %w", err)
	}

	if rules, ok := m["rules"].([]any); ok {
		fmt.Printf("%-40s %-10s %-10s %-10s\n", "规则名", "节点数", "边数", "版本")
		fmt.Println(strings.Repeat("-", 75))
		for _, r := range rules {
			rule := r.(map[string]any)
			name := fmt.Sprintf("%v", rule["name"])
			nodeCount := fmt.Sprintf("%v", rule["node_count"])
			edgeCount := fmt.Sprintf("%v", rule["edge_count"])
			version := fmt.Sprintf("%v", rule["version"])
			fmt.Printf("%-40s %-10s %-10s %-10s\n", name, nodeCount, edgeCount, version)
		}
		return nil
	}

	fmt.Println(string(data))
	return nil
}

var _ = time.Time{}
var _ = strconv.Atoi