
/**
 * @param T
 */
export interface WSMessage<T = any> {
  type: string;
  payload: T;
}