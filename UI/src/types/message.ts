export type message = {
    id:string;
    content:string;
    imageUrl:string|null;
    author:author|null;
    createdAt:string;
}

export type author ={
    id:string;
    name:string;
    displayName:string;
}