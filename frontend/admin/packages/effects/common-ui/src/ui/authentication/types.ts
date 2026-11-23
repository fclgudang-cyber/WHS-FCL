interface AuthenticationProps {
  /**
   * @zh_CN Code login path
   */
  codeLoginPath?: string;
  /**
   * @zh_CN Forgot password path
   */
  forgetPasswordPath?: string;

  /**
   * @zh_CN Whether it is in the loading state
   */
  loading?: boolean;

  /**
   * @zh_CN QR code login path
   */
  qrCodeLoginPath?: string;

  /**
   * @zh_CN Registration path
   */
  registerPath?: string;

  /**
   * @zh_CN Whether to show code login
   */
  showCodeLogin?: boolean;
  /**
   * @zh_CN Whether to show forgot password
   */
  showForgetPassword?: boolean;

  /**
   * @zh_CN Whether to show QR code login
   */
  showQrcodeLogin?: boolean;

  /**
   * @zh_CN Whether to show the register button
   */
  showRegister?: boolean;

  /**
   * @zh_CN Whether to show remember me
   */
  showRememberMe?: boolean;

  /**
   * @zh_CN Whether to show third-party login
   */
  showThirdPartyLogin?: boolean;

  /**
   * @zh_CN Login form subtitle
   */
  subTitle?: string;

  /**
   * @zh_CN Login form title
   */
  title?: string;
  /**
   * @zh_CN Submit button text
   */
  submitButtonText?: string;
}

export type { AuthenticationProps };
