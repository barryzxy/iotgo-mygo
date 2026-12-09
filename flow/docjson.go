package flow

import (
	"encoding/json"
	"fmt"
)

// DocSchemaVersion 是本包读写画面文件时的形状版本。写在信封而非 Doc 上：
// 代码构建的画面不声明会进哪个文件；从文件回来的 Doc 须与写入时相等。
const DocSchemaVersion = 1

// docFile 是文件中存放的画面。
type docFile struct {
	SchemaVersion int  `json:"schemaVersion"`
	Doc           *Doc `json:"doc"`
}

// LoadDoc 从 JSON 读出画面。结果经 Validate：连线指向不存在节点时，
// 宜在入口拒绝而非画半幅。
func LoadDoc(data []byte) (*Doc, error) {
	var f docFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("flow: %w", err)
	}
	if f.SchemaVersion != DocSchemaVersion {
		return nil, fmt.Errorf("flow: screen is schema %d, this reads %d", f.SchemaVersion, DocSchemaVersion)
	}
	if f.Doc == nil {
		return nil, fmt.Errorf("flow: screen file has no screen in it")
	}
	if err := f.Doc.Validate(); err != nil {
		return nil, err
	}
	return f.Doc, nil
}

// JSON 返回画面在文件中的形态。写出再读回得到同一画面，含引线在画布上的位置与符号路径数据。
func (d *Doc) JSON() ([]byte, error) {
	if d == nil {
		return nil, fmt.Errorf("flow: no screen to write")
	}
	b, err := json.MarshalIndent(docFile{SchemaVersion: DocSchemaVersion, Doc: d}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}
