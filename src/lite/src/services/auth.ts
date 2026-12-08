// 身份云客户端：登录态与账号信息走 react-quanttide-auth（内部即 quanttide-auth 的 AuthClient），
// 这里不再自建服务层——「我的」页只用 useAuth。
export { AuthError, WAKING_HINT } from 'react-quanttide-auth'
export type { UserInfo } from 'react-quanttide-auth'
