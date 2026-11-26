import 'package:flutter_test/flutter_test.dart';
import 'package:wolly_reader/core/api/publishing_models.dart';
void main() {
 test('reader wire DTO validates a published book and round trips metadata', () {
  final json=<String,dynamic>{'deliveryId':'delivery','publicationId':'revision','title':'The Harbour','author':'Ama','description':'A book','language':'en','category':'novel','seriesName':'','seriesPosition':0,'editionLabel':'First edition','creator':'Ama','pageCount':12,'offer':'free','available':true};
  final book=ReaderBook.fromJson(json);
  expect(book.toJson(),json);
  expect(()=>ReaderBook.fromJson({...json,'pageCount':'12'}),throwsFormatException);
  expect(()=>ReaderBook.fromJson({...json}..remove('publicationId')),throwsFormatException);
 });
 test('nullable draft state remains distinct from an empty conversion job', () {
  expect(()=>PublishingTitleView.fromJson({'draft':{},'job':null,'review':null,'publication':null}),throwsFormatException);
 });
}
