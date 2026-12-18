import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import landing from './landing'
import common from './common'
import dashboard from './dashboard'
import checkin from './checkin'
import leaderboard from './leaderboard'
import theme from './theme'
import channelMonitorV2 from './channelMonitorV2'
import batchImage from './batchImage'
import admin from './admin'
import misc from './misc'

export default {
  adminAccessKeys,
  mcp,
  ...landing,
  ...common,
  ...dashboard,
  ...checkin,
  ...leaderboard,
  ...theme,
  ...channelMonitorV2,
  ...batchImage,
  admin,
  ...misc,
}
