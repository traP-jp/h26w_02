export type message = {
    id:string;
    content:string;
    imageUrl:string
    author:author;
    createdAt:string
}

export type author ={
    id:string;
    name:string;
    displayName:string;
}