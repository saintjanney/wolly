import {ReadBook} from '../../../../features/reading/books';
export default async function Page({params}:{params:Promise<{id:string}>}){return <ReadBook id={(await params).id}/>;}
