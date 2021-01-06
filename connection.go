package mongo

import (
	"github.com/globalsign/mgo"
	"time"
)

type Client struct {
	session *mgo.Session
	db		*mgo.Database
}

func NewMongoConnection(host, port, databaseName, username, password string) (*Client, error) {
	addr := host + ":" + port
	mongoDialInfo := &mgo.DialInfo{
		Addrs:    []string{addr},
		Database: databaseName,
		Username: username,
		Password: password,
		Timeout:  60 * time.Second,
	}

	session, err := mgo.DialWithInfo(mongoDialInfo)
	if err != nil {
		return nil, err
	}
	session.SetBatch(10000)
	session.SetSocketTimeout(1 * time.Hour)
	return &Client{
		session: session,
		db:      session.DB(databaseName),
	}, nil
}

func (c *Client) GetDB() *mgo.Database {
	return c.db
}

func (c *Client) GetSession() *mgo.Session {
	return c.session
}

func (c *Client) SetDB(db *mgo.Database) {
	c.db = db
} 

func (c *Client) SetSession(session *mgo.Session) {
	c.session = session
}
