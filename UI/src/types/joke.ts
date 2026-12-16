import type { message } from "./message";

export type joke = {
    id:string;
    prompt:string;
    message:message;
    wStampCount:number;
    totalStampCount:number;
}
