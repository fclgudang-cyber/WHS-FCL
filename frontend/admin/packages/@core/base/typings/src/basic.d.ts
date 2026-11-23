interface BasicOption {
  label: string;
  value: string;
}

type SelectOption = BasicOption;

type TabOption = BasicOption;

interface BasicUserInfo {
  /**
   * Avatar
   */
  avatar: string;
  /**
   * User id
   */
  id: number;
  /**
   * User nickname
   */
  nickname: string;
  /**
   * User real name
   */
  realname: string;
  /**
   * User role
   */
  roles?: string[];
  /**
   * Username
   */
  username: string;
}

type ClassType = Array<object | string> | object | string;

export type { BasicOption, BasicUserInfo, ClassType, SelectOption, TabOption };
