export class OpenWhistleError extends Error {
  readonly status: number;
  readonly detail: unknown;

  constructor(message: string, status: number, detail: unknown) {
    super(message);
    this.name = "OpenWhistleError";
    this.status = status;
    this.detail = detail;
  }
}
