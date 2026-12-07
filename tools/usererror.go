package tools

import (
	"github.com/Kuniwak/puml-parallel/v14/toolmsg"
	"github.com/Kuniwak/puml-parallel/v14/usererr"
)

// UserFacing is implemented by an error whose own message is the one to show.
// It is usererr.UserFacing under the name this layer has always called it.
type UserFacing = usererr.UserFacing

// UserFacingError formats err for end-user display (toolmsg.Message).
var UserFacingError = toolmsg.Message
