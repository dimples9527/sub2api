import overview from './overview'
import channels from './channels'
import accounts from './accounts'
import resources from './resources'
import ops from './ops'
import settings from './settings'
import rechargePromo from './rechargePromo'
import checkInConfig from './checkInConfig'
import checkInSuspicious from './checkInSuspicious'
import audit from './audit'
import promptAudit from './promptAudit'
import plugins from './plugins'

export default {
  ...overview,
  ...channels,
  ...accounts,
  ...resources,
  ...ops,
  ...settings,
  ...rechargePromo,
  ...checkInConfig,
  ...checkInSuspicious,
  ...audit,
  ...promptAudit,
  ...plugins,
}
