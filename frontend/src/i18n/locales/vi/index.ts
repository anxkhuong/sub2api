// Vietnamese messages were drafted offline using the Argos Translate English–Vietnamese
// package derived from OPUS-MT by Jörg Tiedemann and Santhosh Thottingal (CC BY 4.0).
import adminAccessKeys from './adminAccessKeys'
import mcp from './mcp'
import landing from './landing'
import publicSite from './publicSite'
import common from './common'
import dashboard from './dashboard'
import channelMonitorV2 from './channelMonitorV2'
import batchImage from './batchImage'
import admin from './admin'
import misc from './misc'

export default {
  adminAccessKeys,
  mcp,
  ...landing,
  publicSite,
  ...common,
  ...dashboard,
  ...channelMonitorV2,
  ...batchImage,
  admin,
  ...misc,
}
