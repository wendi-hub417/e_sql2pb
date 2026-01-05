package logic

import (
	"database/sql"
	"fmt"
	_ "github.com/go-sql-driver/mysql" // 导入MySQL驱动
	"github.com/wendi-hub417/e_sql2pb/sql2pb/internal/pkg"
	"log"
	"os"
	"strings"
)

type Config struct {
	DBType          string
	Host            string
	Port            int
	User            string
	Password        string
	Schema          string
	Table           string
	ServiceName     string
	PackageName     string
	GoPackageName   string
	IgnoreTableStr  string
	IgnoreColumnStr string
	FieldStyle      string
}

func DB2Proto(config *Config) {
	fmt.Println("sql2pb called", config)
	connStr := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s", config.User, config.Password, config.Host, config.Port, config.Schema)
	db, err := sql.Open(config.DBType, connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	ignoreTables := strings.Split(config.IgnoreTableStr, ",")
	ignoreColumns := strings.Split(config.IgnoreColumnStr, ",")
	s, err := pkg.GenerateSchema(db, config.Table, ignoreTables, ignoreColumns, config.ServiceName, config.GoPackageName, config.PackageName, config.FieldStyle)
	if nil != err {
		log.Fatal(err)
	}
	if nil != s {
		sStr := s.String()
		filePath := "product.proto" // 可以考虑将文件名作为参数
		err = os.WriteFile(filePath, []byte(sStr), 0644)
		if err != nil {
			log.Fatalf("保存Protobuf文件失败: %v", err)
		}
		log.Printf("Protobuf文件已保存到: %s", filePath)
	}
}
