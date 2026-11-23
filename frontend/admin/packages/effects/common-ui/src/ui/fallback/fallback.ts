interface FallbackProps {
  /**
   * Description
   */
  description?: string;
  /**
   *  @zh_CN Home route path
   *  @default /
   */
  homePath?: string;
  /**
   * @zh_CN Default image to display
   * @default pageNotFoundSvg
   */
  image?: string;
  /**
   *  @zh_CN Built-in type
   */
  status?: '403' | '404' | '500' | 'coming-soon' | 'offline';
  /**
   *  @zh_CN Page prompt text
   */
  title?: string;
}
export type { FallbackProps };
