package models

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/suite"
)

type StoreSocialLinkTestSuite struct {
	suite.Suite
}

func (suite *StoreSocialLinkTestSuite) TestTableName() {
	link := StoreSocialLink{}
	assert.Equal(suite.T(), "store_social_links", link.TableName())
}

func (suite *StoreSocialLinkTestSuite) TestSocialLinkTypeConstants() {
	assert.Equal(suite.T(), SocialLinkType("facebook"), SocialLinkTypeFacebook)
	assert.Equal(suite.T(), SocialLinkType("instagram"), SocialLinkTypeInstagram)
	assert.Equal(suite.T(), SocialLinkType("tiktok"), SocialLinkTypeTikTok)
	assert.Equal(suite.T(), SocialLinkType("phone"), SocialLinkTypePhone)
	assert.Equal(suite.T(), SocialLinkType("custom"), SocialLinkTypeCustom)
}

func TestStoreSocialLinkTestSuite(t *testing.T) {
	suite.Run(t, new(StoreSocialLinkTestSuite))
}
