// 必须像谓词，而不是只出现在列名里
predicateRe = regexp.MustCompile(`(?i)tenant_id\s*(=|<>|<|>|\bin\b)\s*[?$:'"]`)
// 写入单独判：租户必须落在列里
insertRe = regexp.MustCompile(`(?i)^insert\s+into\s+orders\b`)
