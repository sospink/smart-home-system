import type { AuthUser } from "../types/api";

// hasPermission 负责根据当前登录态判断页面按钮是否可操作。
export function hasPermission(user: AuthUser | null, permissionCode: string) {
  if (!user) {
    return false;
  }

  if (user.role_code === "admin") {
    return true;
  }

  return user.permission_codes.includes(permissionCode);
}
