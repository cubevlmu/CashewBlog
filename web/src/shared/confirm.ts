import { reactive } from "vue";

export interface ConfirmOptions {
  header: string;
  message: string;
  acceptLabel?: string;
  rejectLabel?: string;
  danger?: boolean;
  accept?: () => void | Promise<void>;
  reject?: () => void;
  onHide?: () => void;
}

export const confirmState = reactive({
  visible: false,
  header: "",
  message: "",
  acceptLabel: "确认",
  rejectLabel: "取消",
  danger: false,
  busy: false,
});

let currentCallbacks: Pick<ConfirmOptions, "accept" | "reject" | "onHide"> | null = null;

export function requestConfirm(options: ConfirmOptions): void {
  confirmState.header = options.header;
  confirmState.message = options.message;
  confirmState.acceptLabel = options.acceptLabel ?? "确认";
  confirmState.rejectLabel = options.rejectLabel ?? "取消";
  confirmState.danger = options.danger ?? false;
  confirmState.busy = false;
  currentCallbacks = {
    accept: options.accept,
    reject: options.reject,
    onHide: options.onHide,
  };
  confirmState.visible = true;
}

export function askConfirm(options: Omit<ConfirmOptions, "accept" | "reject" | "onHide">): Promise<boolean> {
  return new Promise<boolean>((resolve) => {
    let settled = false;
    requestConfirm({
      ...options,
      accept: () => {
        settled = true;
        resolve(true);
      },
      reject: () => {
        settled = true;
        resolve(false);
      },
      onHide: () => {
        if (!settled) resolve(false);
      },
    });
  });
}

export async function handleConfirmAccept(): Promise<void> {
  const cb = currentCallbacks?.accept;
  currentCallbacks = null;
  confirmState.busy = true;
  try {
    await cb?.();
  } finally {
    confirmState.busy = false;
    confirmState.visible = false;
  }
}

export function handleConfirmReject(): void {
  const cb = currentCallbacks?.reject;
  currentCallbacks = null;
  confirmState.visible = false;
  cb?.();
}

export function handleConfirmHide(): void {
  const cb = currentCallbacks?.onHide;
  currentCallbacks = null;
  confirmState.visible = false;
  cb?.();
}
