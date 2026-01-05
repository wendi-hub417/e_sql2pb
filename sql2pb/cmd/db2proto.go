package cmd

import (
	"github.com/spf13/cobra"
	"github.com/wendi-hub417/e_sql2pb/sql2pb/internal/logic"
)

// db2protoCmd represents the sql2pb command
var db2protoCmd = &cobra.Command{
	Use:   "sql2pb",
	Short: "A brief description of your command",
	Long: `A longer description that spans multiple lines and likely contains examples
and usage of using your command. For example:

Cobra is a CLI library for Go that empowers applications.
This application is a tool to generate the needed files
to quickly create a Cobra application.`,
	Run: func(cmd *cobra.Command, args []string) {
		//logic.DB2Proto(&dbType, host, args...)
	},
}

var (
	dbType          string
	host            string
	port            int
	user            string
	password        string
	schema          string
	table           string
	serviceName     string
	packageName     string
	goPackageName   string
	ignoreTableStr  string
	ignoreColumnStr string
	fieldStyle      string
)

func init() {
	rootCmd.AddCommand(db2protoCmd)

	db2protoCmd.Flags().StringVarP(&dbType, "db", "D", "mysql", "the database type")
	db2protoCmd.Flags().StringVarP(&host, "host", "H", "localhost", "the database host")
	db2protoCmd.Flags().IntVarP(&port, "port", "P", 3306, "the database port")
	db2protoCmd.Flags().StringVarP(&user, "user", "U", "root", "the database user")
	db2protoCmd.Flags().StringVarP(&password, "password", "p", "", "the database password")
	db2protoCmd.Flags().StringVarP(&schema, "schema", "s", "", "the database schema")
	db2protoCmd.Flags().StringVarP(&table, "table", "t", "*", "the table schema, multiple tables ',' split.")

	db2protoCmd.Flags().StringVar(&serviceName, "service_name", "", "the protobuf service name, defaults to the database schema.")
	db2protoCmd.Flags().StringVar(&packageName, "package", "", "the protocol buffer package. defaults to the database schema.")
	db2protoCmd.Flags().StringVar(&goPackageName, "go_package", "", "the protocol buffer go_package. defaults to the database schema.")
	db2protoCmd.Flags().StringVar(&ignoreTableStr, "ignore_tables", "", "a comma spaced list of tables to ignore")
	db2protoCmd.Flags().StringVar(&ignoreColumnStr, "ignore_columns", "", "a comma spaced list of mysql columns to ignore")
	db2protoCmd.Flags().StringVar(&fieldStyle, "field_style", "sqlPb", "gen protobuf field style, sql_pb | sqlPb")

	db2protoCmd.Run = func(cmd *cobra.Command, args []string) {
		// 创建配置对象并传递所有参数
		config := &logic.Config{
			DBType:          dbType,
			Host:            host,
			Port:            port,
			User:            user,
			Password:        password,
			Schema:          schema,
			Table:           table,
			ServiceName:     serviceName,
			PackageName:     packageName,
			GoPackageName:   goPackageName,
			IgnoreTableStr:  ignoreTableStr,
			IgnoreColumnStr: ignoreColumnStr,
			FieldStyle:      fieldStyle,
		}

		// 调用业务逻辑生成proto文件
		logic.DB2Proto(config)
	}
}
