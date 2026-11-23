import type { ClassType } from '@vben/types';

import type { CSSProperties } from 'vue';

export interface CaptchaData {
  /**
   * x
   */
  x: number;
  /**
   * y
   */
  y: number;
  /**
   * Timestamp
   */
  t: number;
}
export interface CaptchaPoint extends CaptchaData {
  /**
   * Data index
   */
  i: number;
}
export interface PointSelectionCaptchaCardProps {
  /**
   * Captcha image
   */
  captchaImage: string;
  /**
   * Captcha image height
   * @default '220px'
   */
  height?: number | string;
  /**
   * Horizontal padding
   * @default '12px'
   */
  paddingX?: number | string;
  /**
   * Vertical padding
   * @default '16px'
   */
  paddingY?: number | string;
  /**
   * Title
   * @default 'Please follow the image and click in order'
   */
  title?: string;
  /**
   * Captcha image width
   * @default '300px'
   */
  width?: number | string;
}

export interface PointSelectionCaptchaProps
  extends PointSelectionCaptchaCardProps {
  /**
   * Whether to show the confirm button
   * @default false
   */
  showConfirm?: boolean;
  /**
   * Hint image
   * @default ''
   */
  hintImage?: string;
  /**
   * Hint text
   * @default ''
   */
  hintText?: string;
}

export interface SliderCaptchaProps {
  class?: ClassType;
  /**
   * @description Slider style
   * @default {}
   */
  actionStyle?: CSSProperties;

  /**
   * @description Slider bar style
   * @default {}
   */
  barStyle?: CSSProperties;

  /**
   * @description Content style
   * @default {}
   */
  contentStyle?: CSSProperties;

  /**
   * @description Component style
   * @default {}
   */
  wrapperStyle?: CSSProperties;

  /**
   * @description Whether to use as a slot for linked components; see the rotation captcha component for reference
   * @default false
   */
  isSlot?: boolean;

  /**
   * @description Verification success message
   * @default 'Verification passed'
   */
  successText?: string;

  /**
   * @description Hint text
   * @default 'Please drag the slider'
   */
  text?: string;
}

export interface SliderRotateCaptchaProps {
  /**
   * @description Rotation angle
   * @default 20
   */
  diffDegree?: number;

  /**
   * @description Image width
   * @default 260
   */
  imageSize?: number;

  /**
   * @description Image style
   * @default {}
   */
  imageWrapperStyle?: CSSProperties;

  /**
   * @description Maximum rotation angle
   * @default 270
   */
  maxDegree?: number;

  /**
   * @description Minimum rotation angle
   * @default 90
   */
  minDegree?: number;

  /**
   * @description Image URL
   */
  src?: string;
  /**
   * @description Default hint text
   */
  defaultTip?: string;
}

export interface CaptchaVerifyPassingData {
  isPassing: boolean;
  time: number | string;
}

export interface SliderCaptchaActionType {
  resume: () => void;
}

export interface SliderRotateVerifyPassingData {
  event: MouseEvent | TouchEvent;
  moveDistance: number;
  moveX: number;
}
