declare global {
  interface Window {
    QRCode: new (
      el: HTMLElement,
      options: {
        text: string;
        width?: number;
        height?: number;
        colorDark?: string;
        colorLight?: string;
      },
    ) => void;
  }
}

export {};
