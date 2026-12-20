package mail

import (
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	_ "github.com/spo-iitk/ras-backend/config"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	user    string
	pass    string
	host    string
	port    string
	webteam string
	batch   int
	sender  string
	db      *gorm.DB
)

func init() {
	logrus.Info("Initializing mailer")

	user = viper.GetString("MAIL.USER")
	sender = user + "@iitk.ac.in"

	pass = viper.GetString("MAIL.PASS")
	host = viper.GetString("MAIL.HOST")
	port = viper.GetString("MAIL.PORT")
	webteam = viper.GetString("MAIL.WEBTEAM")

	batch = viper.GetInt("MAIL.BATCH")

	openLogConnection()
}

// openLogConnection keeps mail audit logs in the existing auth database. Mail
// can be initiated by several services, so this gives it one shared store
// without persisting the actual message content.
func openLogConnection() {
	dbName := viper.GetString("DBNAME.AUTH")
	userName := dbName + viper.GetString("DATABASE.USER")
	dsn := "host=" + viper.GetString("DATABASE.HOST") +
		" user=" + userName +
		" password=" + viper.GetString("DATABASE.PASSWORD") +
		" dbname=" + dbName +
		" port=" + viper.GetString("DATABASE.PORT") +
		" sslmode=disable TimeZone=Asia/Kolkata"

	database, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logrus.Fatal("Failed to connect to mail log database: ", err)
		panic(err)
	}

	db = database
	if err := db.AutoMigrate(&MailLog{}); err != nil {
		logrus.Fatal("Failed to migrate mail log database: ", err)
		panic(err)
	}
}
