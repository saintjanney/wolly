// Generated from contracts/openapi/wolly.v1.json. Do not edit.

Map<String, dynamic> _object(Object? v) { if (v is Map<String, dynamic>) return v; throw const FormatException('Expected an object'); }
List<dynamic> _list(Object? v) { if (v is List) return v; throw const FormatException('Expected an array'); }
String _string(Object? v) { if (v is String) return v; throw const FormatException('Expected a string'); }
int _integer(Object? v) { if (v is int) return v; throw const FormatException('Expected an integer'); }
bool _boolean(Object? v) { if (v is bool) return v; throw const FormatException('Expected a boolean'); }
Object? _get(Map<String, dynamic> v, String key) { if (!v.containsKey(key)) throw FormatException('Missing $key'); return v[key]; }

class PublishingDraft {
  final String id;
  final String ownerId;
  final String editionId;
  final String languageEditionId;
  final String deliveryId;
  final String seriesId;
  final String seriesName;
  final int seriesPosition;
  final String name;
  final String description;
  final String author;
  final String language;
  final String category;
  final String editionLabel;
  final String coverId;
  final String jobId;
  final int version;
  final String? titleId;
  final String? contentType;
  final List<String>? authors;
  final String? genre;

  const PublishingDraft({required this.id, required this.ownerId, required this.editionId, required this.languageEditionId, required this.deliveryId, required this.seriesId, required this.seriesName, required this.seriesPosition, required this.name, required this.description, required this.author, required this.language, required this.category, required this.editionLabel, required this.coverId, required this.jobId, required this.version, this.titleId, this.contentType, this.authors, this.genre});

  factory PublishingDraft.fromJson(Map<String,dynamic> json) => PublishingDraft(id: _string(_get(json, 'id')), ownerId: _string(_get(json, 'ownerId')), editionId: _string(_get(json, 'editionId')), languageEditionId: _string(_get(json, 'languageEditionId')), deliveryId: _string(_get(json, 'deliveryId')), seriesId: _string(_get(json, 'seriesId')), seriesName: _string(_get(json, 'seriesName')), seriesPosition: _integer(_get(json, 'seriesPosition')), name: _string(_get(json, 'name')), description: _string(_get(json, 'description')), author: _string(_get(json, 'author')), language: _string(_get(json, 'language')), category: _string(_get(json, 'category')), editionLabel: _string(_get(json, 'editionLabel')), coverId: _string(_get(json, 'coverId')), jobId: _string(_get(json, 'jobId')), version: _integer(_get(json, 'version')), titleId: json['titleId'] == null ? null : _string(json['titleId']), contentType: json['contentType'] == null ? null : _string(json['contentType']), authors: json['authors'] == null ? null : _list(json['authors']).map((item) => _string(item)).toList(), genre: json['genre'] == null ? null : _string(json['genre']));

  Map<String,dynamic> toJson() => {'id': id, 'ownerId': ownerId, 'editionId': editionId, 'languageEditionId': languageEditionId, 'deliveryId': deliveryId, 'seriesId': seriesId, 'seriesName': seriesName, 'seriesPosition': seriesPosition, 'name': name, 'description': description, 'author': author, 'language': language, 'category': category, 'editionLabel': editionLabel, 'coverId': coverId, 'jobId': jobId, 'version': version, if (titleId != null) 'titleId': titleId, if (contentType != null) 'contentType': contentType, if (authors != null) 'authors': authors!.map((item) => item).toList(), if (genre != null) 'genre': genre};
}

class PublishingProfile {
  final String displayName;
  final String bio;
  final int version;

  const PublishingProfile({required this.displayName, required this.bio, required this.version});

  factory PublishingProfile.fromJson(Map<String,dynamic> json) => PublishingProfile(displayName: _string(_get(json, 'displayName')), bio: _string(_get(json, 'bio')), version: _integer(_get(json, 'version')));

  Map<String,dynamic> toJson() => {'displayName': displayName, 'bio': bio, 'version': version};
}

class PublishingSeries {
  final String id;
  final String name;

  const PublishingSeries({required this.id, required this.name});

  factory PublishingSeries.fromJson(Map<String,dynamic> json) => PublishingSeries(id: _string(_get(json, 'id')), name: _string(_get(json, 'name')));

  Map<String,dynamic> toJson() => {'id': id, 'name': name};
}

class PublishingReport {
  final int pageCount;
  final int wordCount;
  final int chapterCount;
  final List<String> warnings;
  final String sourceFormat;
  final int? durationSeconds;

  const PublishingReport({required this.pageCount, required this.wordCount, required this.chapterCount, required this.warnings, required this.sourceFormat, this.durationSeconds});

  factory PublishingReport.fromJson(Map<String,dynamic> json) => PublishingReport(pageCount: _integer(_get(json, 'pageCount')), wordCount: _integer(_get(json, 'wordCount')), chapterCount: _integer(_get(json, 'chapterCount')), warnings: _list(_get(json, 'warnings')).map((item) => _string(item)).toList(), sourceFormat: _string(_get(json, 'sourceFormat')), durationSeconds: json['durationSeconds'] == null ? null : _integer(json['durationSeconds']));

  Map<String,dynamic> toJson() => {'pageCount': pageCount, 'wordCount': wordCount, 'chapterCount': chapterCount, 'warnings': warnings.map((item) => item).toList(), 'sourceFormat': sourceFormat, if (durationSeconds != null) 'durationSeconds': durationSeconds};
}

class PublishingJob {
  final String id;
  final String status;
  final String sourceId;
  final String pdfId;
  final String epubId;
  final String error;
  final PublishingReport report;
  final String? audioId;

  const PublishingJob({required this.id, required this.status, required this.sourceId, required this.pdfId, required this.epubId, required this.error, required this.report, this.audioId});

  factory PublishingJob.fromJson(Map<String,dynamic> json) => PublishingJob(id: _string(_get(json, 'id')), status: _string(_get(json, 'status')), sourceId: _string(_get(json, 'sourceId')), pdfId: _string(_get(json, 'pdfId')), epubId: _string(_get(json, 'epubId')), error: _string(_get(json, 'error')), report: PublishingReport.fromJson(_object(_get(json, 'report'))), audioId: json['audioId'] == null ? null : _string(json['audioId']));

  Map<String,dynamic> toJson() => {'id': id, 'status': status, 'sourceId': sourceId, 'pdfId': pdfId, 'epubId': epubId, 'error': error, 'report': report.toJson(), if (audioId != null) 'audioId': audioId};
}

class PublishingSnapshot {
  final PublishingDraft draft;
  final PublishingJob job;
  final PublishingProfile profile;
  final String sourceHash;
  final String pdfHash;
  final String coverHash;
  final String? audioHash;

  const PublishingSnapshot({required this.draft, required this.job, required this.profile, required this.sourceHash, required this.pdfHash, required this.coverHash, this.audioHash});

  factory PublishingSnapshot.fromJson(Map<String,dynamic> json) => PublishingSnapshot(draft: PublishingDraft.fromJson(_object(_get(json, 'draft'))), job: PublishingJob.fromJson(_object(_get(json, 'job'))), profile: PublishingProfile.fromJson(_object(_get(json, 'profile'))), sourceHash: _string(_get(json, 'sourceHash')), pdfHash: _string(_get(json, 'pdfHash')), coverHash: _string(_get(json, 'coverHash')), audioHash: json['audioHash'] == null ? null : _string(json['audioHash']));

  Map<String,dynamic> toJson() => {'draft': draft.toJson(), 'job': job.toJson(), 'profile': profile.toJson(), 'sourceHash': sourceHash, 'pdfHash': pdfHash, 'coverHash': coverHash, if (audioHash != null) 'audioHash': audioHash};
}

class PublishingReview {
  final String id;
  final PublishingSnapshot snapshot;
  final String rightsId;
  final String agreementVersion;
  final String agreementHash;
  final String status;
  final int version;
  final String reason;
  final String reviewerId;
  final String createdAt;

  const PublishingReview({required this.id, required this.snapshot, required this.rightsId, required this.agreementVersion, required this.agreementHash, required this.status, required this.version, required this.reason, required this.reviewerId, required this.createdAt});

  factory PublishingReview.fromJson(Map<String,dynamic> json) => PublishingReview(id: _string(_get(json, 'id')), snapshot: PublishingSnapshot.fromJson(_object(_get(json, 'snapshot'))), rightsId: _string(_get(json, 'rightsId')), agreementVersion: _string(_get(json, 'agreementVersion')), agreementHash: _string(_get(json, 'agreementHash')), status: _string(_get(json, 'status')), version: _integer(_get(json, 'version')), reason: _string(_get(json, 'reason')), reviewerId: _string(_get(json, 'reviewerId')), createdAt: _string(_get(json, 'createdAt')));

  Map<String,dynamic> toJson() => {'id': id, 'snapshot': snapshot.toJson(), 'rightsId': rightsId, 'agreementVersion': agreementVersion, 'agreementHash': agreementHash, 'status': status, 'version': version, 'reason': reason, 'reviewerId': reviewerId, 'createdAt': createdAt};
}

class PublishingPublication {
  final String id;
  final PublishingSnapshot snapshot;
  final String state;
  final int version;

  const PublishingPublication({required this.id, required this.snapshot, required this.state, required this.version});

  factory PublishingPublication.fromJson(Map<String,dynamic> json) => PublishingPublication(id: _string(_get(json, 'id')), snapshot: PublishingSnapshot.fromJson(_object(_get(json, 'snapshot'))), state: _string(_get(json, 'state')), version: _integer(_get(json, 'version')));

  Map<String,dynamic> toJson() => {'id': id, 'snapshot': snapshot.toJson(), 'state': state, 'version': version};
}

class PublishingTitleView {
  final PublishingDraft draft;
  final PublishingJob? job;
  final PublishingReview? review;
  final PublishingPublication? publication;

  const PublishingTitleView({required this.draft, required this.job, required this.review, required this.publication});

  factory PublishingTitleView.fromJson(Map<String,dynamic> json) => PublishingTitleView(draft: PublishingDraft.fromJson(_object(_get(json, 'draft'))), job: _get(json, 'job') == null ? null : PublishingJob.fromJson(_object(_get(json, 'job'))), review: _get(json, 'review') == null ? null : PublishingReview.fromJson(_object(_get(json, 'review'))), publication: _get(json, 'publication') == null ? null : PublishingPublication.fromJson(_object(_get(json, 'publication'))));

  Map<String,dynamic> toJson() => {'draft': draft.toJson(), 'job': job?.toJson(), 'review': review?.toJson(), 'publication': publication?.toJson()};
}

class PublishingReadiness {
  final int version;
  final bool ready;
  final List<String> issues;
  final List<String> warnings;
  final String previewHash;
  final String agreementVersion;
  final String agreementText;

  const PublishingReadiness({required this.version, required this.ready, required this.issues, required this.warnings, required this.previewHash, required this.agreementVersion, required this.agreementText});

  factory PublishingReadiness.fromJson(Map<String,dynamic> json) => PublishingReadiness(version: _integer(_get(json, 'version')), ready: _boolean(_get(json, 'ready')), issues: _list(_get(json, 'issues')).map((item) => _string(item)).toList(), warnings: _list(_get(json, 'warnings')).map((item) => _string(item)).toList(), previewHash: _string(_get(json, 'previewHash')), agreementVersion: _string(_get(json, 'agreementVersion')), agreementText: _string(_get(json, 'agreementText')));

  Map<String,dynamic> toJson() => {'version': version, 'ready': ready, 'issues': issues.map((item) => item).toList(), 'warnings': warnings.map((item) => item).toList(), 'previewHash': previewHash, 'agreementVersion': agreementVersion, 'agreementText': agreementText};
}

class PublishingSubmission {
  final int version;
  final String agreementVersion;
  final String previewHash;
  final bool rightsConfirmed;
  final bool previewConfirmed;
  final String offer;

  const PublishingSubmission({required this.version, required this.agreementVersion, required this.previewHash, required this.rightsConfirmed, required this.previewConfirmed, required this.offer});

  factory PublishingSubmission.fromJson(Map<String,dynamic> json) => PublishingSubmission(version: _integer(_get(json, 'version')), agreementVersion: _string(_get(json, 'agreementVersion')), previewHash: _string(_get(json, 'previewHash')), rightsConfirmed: _boolean(_get(json, 'rightsConfirmed')), previewConfirmed: _boolean(_get(json, 'previewConfirmed')), offer: _string(_get(json, 'offer')));

  Map<String,dynamic> toJson() => {'version': version, 'agreementVersion': agreementVersion, 'previewHash': previewHash, 'rightsConfirmed': rightsConfirmed, 'previewConfirmed': previewConfirmed, 'offer': offer};
}

class PublishingDecision {
  final int version;
  final String action;
  final String reason;
  final bool rightsVerified;

  const PublishingDecision({required this.version, required this.action, required this.reason, required this.rightsVerified});

  factory PublishingDecision.fromJson(Map<String,dynamic> json) => PublishingDecision(version: _integer(_get(json, 'version')), action: _string(_get(json, 'action')), reason: _string(_get(json, 'reason')), rightsVerified: _boolean(_get(json, 'rightsVerified')));

  Map<String,dynamic> toJson() => {'version': version, 'action': action, 'reason': reason, 'rightsVerified': rightsVerified};
}

class ReaderBook {
  final String deliveryId;
  final String publicationId;
  final String title;
  final String author;
  final String description;
  final String language;
  final String category;
  final String seriesName;
  final int seriesPosition;
  final String editionLabel;
  final String creator;
  final int pageCount;
  final String offer;
  final bool available;
  final List<String> formats;
  final String defaultFormat;
  final String? titleId;
  final String? contentType;
  final List<String>? authors;
  final String? genre;
  final int? durationSeconds;

  const ReaderBook({required this.deliveryId, required this.publicationId, required this.title, required this.author, required this.description, required this.language, required this.category, required this.seriesName, required this.seriesPosition, required this.editionLabel, required this.creator, required this.pageCount, required this.offer, required this.available, required this.formats, required this.defaultFormat, this.titleId, this.contentType, this.authors, this.genre, this.durationSeconds});

  factory ReaderBook.fromJson(Map<String,dynamic> json) => ReaderBook(deliveryId: _string(_get(json, 'deliveryId')), publicationId: _string(_get(json, 'publicationId')), title: _string(_get(json, 'title')), author: _string(_get(json, 'author')), description: _string(_get(json, 'description')), language: _string(_get(json, 'language')), category: _string(_get(json, 'category')), seriesName: _string(_get(json, 'seriesName')), seriesPosition: _integer(_get(json, 'seriesPosition')), editionLabel: _string(_get(json, 'editionLabel')), creator: _string(_get(json, 'creator')), pageCount: _integer(_get(json, 'pageCount')), offer: _string(_get(json, 'offer')), available: _boolean(_get(json, 'available')), formats: _list(_get(json, 'formats')).map((item) => _string(item)).toList(), defaultFormat: _string(_get(json, 'defaultFormat')), titleId: json['titleId'] == null ? null : _string(json['titleId']), contentType: json['contentType'] == null ? null : _string(json['contentType']), authors: json['authors'] == null ? null : _list(json['authors']).map((item) => _string(item)).toList(), genre: json['genre'] == null ? null : _string(json['genre']), durationSeconds: json['durationSeconds'] == null ? null : _integer(json['durationSeconds']));

  Map<String,dynamic> toJson() => {'deliveryId': deliveryId, 'publicationId': publicationId, 'title': title, 'author': author, 'description': description, 'language': language, 'category': category, 'seriesName': seriesName, 'seriesPosition': seriesPosition, 'editionLabel': editionLabel, 'creator': creator, 'pageCount': pageCount, 'offer': offer, 'available': available, 'formats': formats.map((item) => item).toList(), 'defaultFormat': defaultFormat, if (titleId != null) 'titleId': titleId, if (contentType != null) 'contentType': contentType, if (authors != null) 'authors': authors!.map((item) => item).toList(), if (genre != null) 'genre': genre, if (durationSeconds != null) 'durationSeconds': durationSeconds};
}

class ReaderProgress {
  final String publicationId;
  final int page;
  final int version;
  final String format;
  final String location;
  final int progression;
  final int? positionSeconds;

  const ReaderProgress({required this.publicationId, required this.page, required this.version, required this.format, required this.location, required this.progression, this.positionSeconds});

  factory ReaderProgress.fromJson(Map<String,dynamic> json) => ReaderProgress(publicationId: _string(_get(json, 'publicationId')), page: _integer(_get(json, 'page')), version: _integer(_get(json, 'version')), format: _string(_get(json, 'format')), location: _string(_get(json, 'location')), progression: _integer(_get(json, 'progression')), positionSeconds: json['positionSeconds'] == null ? null : _integer(json['positionSeconds']));

  Map<String,dynamic> toJson() => {'publicationId': publicationId, 'page': page, 'version': version, 'format': format, 'location': location, 'progression': progression, if (positionSeconds != null) 'positionSeconds': positionSeconds};
}

class ReaderEntry {
  final ReaderBook book;
  final ReaderProgress progress;

  const ReaderEntry({required this.book, required this.progress});

  factory ReaderEntry.fromJson(Map<String,dynamic> json) => ReaderEntry(book: ReaderBook.fromJson(_object(_get(json, 'book'))), progress: ReaderProgress.fromJson(_object(_get(json, 'progress'))));

  Map<String,dynamic> toJson() => {'book': book.toJson(), 'progress': progress.toJson()};
}

class PublishingSeriesRequest {
  final String name;

  const PublishingSeriesRequest({required this.name});

  factory PublishingSeriesRequest.fromJson(Map<String,dynamic> json) => PublishingSeriesRequest(name: _string(_get(json, 'name')));

  Map<String,dynamic> toJson() => {'name': name};
}

class ReaderLibraryRequest {
  final String deliveryId;

  const ReaderLibraryRequest({required this.deliveryId});

  factory ReaderLibraryRequest.fromJson(Map<String,dynamic> json) => ReaderLibraryRequest(deliveryId: _string(_get(json, 'deliveryId')));

  Map<String,dynamic> toJson() => {'deliveryId': deliveryId};
}

class PublishingDraftRequest {
  final String name;
  final String description;
  final String author;
  final String language;
  final String category;
  final String editionLabel;
  final String seriesId;
  final int seriesPosition;
  final int version;

  const PublishingDraftRequest({required this.name, required this.description, required this.author, required this.language, required this.category, required this.editionLabel, required this.seriesId, required this.seriesPosition, required this.version});

  factory PublishingDraftRequest.fromJson(Map<String,dynamic> json) => PublishingDraftRequest(name: _string(_get(json, 'name')), description: _string(_get(json, 'description')), author: _string(_get(json, 'author')), language: _string(_get(json, 'language')), category: _string(_get(json, 'category')), editionLabel: _string(_get(json, 'editionLabel')), seriesId: _string(_get(json, 'seriesId')), seriesPosition: _integer(_get(json, 'seriesPosition')), version: _integer(_get(json, 'version')));

  Map<String,dynamic> toJson() => {'name': name, 'description': description, 'author': author, 'language': language, 'category': category, 'editionLabel': editionLabel, 'seriesId': seriesId, 'seriesPosition': seriesPosition, 'version': version};
}

class PublishingProfileEnvelope {
  final PublishingProfile data;

  const PublishingProfileEnvelope({required this.data});

  factory PublishingProfileEnvelope.fromJson(Map<String,dynamic> json) => PublishingProfileEnvelope(data: PublishingProfile.fromJson(_object(_get(json, 'data'))));

  Map<String,dynamic> toJson() => {'data': data.toJson()};
}

class PublishingSeriesListEnvelope {
  final List<PublishingSeries> data;

  const PublishingSeriesListEnvelope({required this.data});

  factory PublishingSeriesListEnvelope.fromJson(Map<String,dynamic> json) => PublishingSeriesListEnvelope(data: _list(_get(json, 'data')).map((item) => PublishingSeries.fromJson(_object(item))).toList());

  Map<String,dynamic> toJson() => {'data': data.map((item) => item.toJson()).toList()};
}

class PublishingSeriesEnvelope {
  final PublishingSeries data;

  const PublishingSeriesEnvelope({required this.data});

  factory PublishingSeriesEnvelope.fromJson(Map<String,dynamic> json) => PublishingSeriesEnvelope(data: PublishingSeries.fromJson(_object(_get(json, 'data'))));

  Map<String,dynamic> toJson() => {'data': data.toJson()};
}

class PublishingDraftListEnvelope {
  final List<PublishingDraft> data;

  const PublishingDraftListEnvelope({required this.data});

  factory PublishingDraftListEnvelope.fromJson(Map<String,dynamic> json) => PublishingDraftListEnvelope(data: _list(_get(json, 'data')).map((item) => PublishingDraft.fromJson(_object(item))).toList());

  Map<String,dynamic> toJson() => {'data': data.map((item) => item.toJson()).toList()};
}

class PublishingDraftEnvelope {
  final PublishingDraft data;

  const PublishingDraftEnvelope({required this.data});

  factory PublishingDraftEnvelope.fromJson(Map<String,dynamic> json) => PublishingDraftEnvelope(data: PublishingDraft.fromJson(_object(_get(json, 'data'))));

  Map<String,dynamic> toJson() => {'data': data.toJson()};
}

class PublishingTitleViewEnvelope {
  final PublishingTitleView data;

  const PublishingTitleViewEnvelope({required this.data});

  factory PublishingTitleViewEnvelope.fromJson(Map<String,dynamic> json) => PublishingTitleViewEnvelope(data: PublishingTitleView.fromJson(_object(_get(json, 'data'))));

  Map<String,dynamic> toJson() => {'data': data.toJson()};
}

class PublishingReadinessEnvelope {
  final PublishingReadiness data;

  const PublishingReadinessEnvelope({required this.data});

  factory PublishingReadinessEnvelope.fromJson(Map<String,dynamic> json) => PublishingReadinessEnvelope(data: PublishingReadiness.fromJson(_object(_get(json, 'data'))));

  Map<String,dynamic> toJson() => {'data': data.toJson()};
}

class PublishingReviewEnvelope {
  final PublishingReview data;

  const PublishingReviewEnvelope({required this.data});

  factory PublishingReviewEnvelope.fromJson(Map<String,dynamic> json) => PublishingReviewEnvelope(data: PublishingReview.fromJson(_object(_get(json, 'data'))));

  Map<String,dynamic> toJson() => {'data': data.toJson()};
}

class PublishingReviewListEnvelope {
  final List<PublishingReview> data;

  const PublishingReviewListEnvelope({required this.data});

  factory PublishingReviewListEnvelope.fromJson(Map<String,dynamic> json) => PublishingReviewListEnvelope(data: _list(_get(json, 'data')).map((item) => PublishingReview.fromJson(_object(item))).toList());

  Map<String,dynamic> toJson() => {'data': data.map((item) => item.toJson()).toList()};
}

class PublishingPublicationListEnvelope {
  final List<PublishingPublication> data;

  const PublishingPublicationListEnvelope({required this.data});

  factory PublishingPublicationListEnvelope.fromJson(Map<String,dynamic> json) => PublishingPublicationListEnvelope(data: _list(_get(json, 'data')).map((item) => PublishingPublication.fromJson(_object(item))).toList());

  Map<String,dynamic> toJson() => {'data': data.map((item) => item.toJson()).toList()};
}

class PublishingPublicationEnvelope {
  final PublishingPublication data;

  const PublishingPublicationEnvelope({required this.data});

  factory PublishingPublicationEnvelope.fromJson(Map<String,dynamic> json) => PublishingPublicationEnvelope(data: PublishingPublication.fromJson(_object(_get(json, 'data'))));

  Map<String,dynamic> toJson() => {'data': data.toJson()};
}

class ReaderBookListEnvelope {
  final List<ReaderBook> data;

  const ReaderBookListEnvelope({required this.data});

  factory ReaderBookListEnvelope.fromJson(Map<String,dynamic> json) => ReaderBookListEnvelope(data: _list(_get(json, 'data')).map((item) => ReaderBook.fromJson(_object(item))).toList());

  Map<String,dynamic> toJson() => {'data': data.map((item) => item.toJson()).toList()};
}

class ReaderEntryListEnvelope {
  final List<ReaderEntry> data;

  const ReaderEntryListEnvelope({required this.data});

  factory ReaderEntryListEnvelope.fromJson(Map<String,dynamic> json) => ReaderEntryListEnvelope(data: _list(_get(json, 'data')).map((item) => ReaderEntry.fromJson(_object(item))).toList());

  Map<String,dynamic> toJson() => {'data': data.map((item) => item.toJson()).toList()};
}

class ReaderBookEnvelope {
  final ReaderBook data;

  const ReaderBookEnvelope({required this.data});

  factory ReaderBookEnvelope.fromJson(Map<String,dynamic> json) => ReaderBookEnvelope(data: ReaderBook.fromJson(_object(_get(json, 'data'))));

  Map<String,dynamic> toJson() => {'data': data.toJson()};
}

class ReaderEntryEnvelope {
  final ReaderEntry data;

  const ReaderEntryEnvelope({required this.data});

  factory ReaderEntryEnvelope.fromJson(Map<String,dynamic> json) => ReaderEntryEnvelope(data: ReaderEntry.fromJson(_object(_get(json, 'data'))));

  Map<String,dynamic> toJson() => {'data': data.toJson()};
}

class ReaderProgressEnvelope {
  final ReaderProgress data;

  const ReaderProgressEnvelope({required this.data});

  factory ReaderProgressEnvelope.fromJson(Map<String,dynamic> json) => ReaderProgressEnvelope(data: ReaderProgress.fromJson(_object(_get(json, 'data'))));

  Map<String,dynamic> toJson() => {'data': data.toJson()};
}

class ReaderProgressRequest {
  final String publicationId;
  final int page;
  final int version;
  final String? format;
  final String? location;
  final int? progression;

  const ReaderProgressRequest({required this.publicationId, required this.page, required this.version, this.format, this.location, this.progression});

  factory ReaderProgressRequest.fromJson(Map<String,dynamic> json) => ReaderProgressRequest(publicationId: _string(_get(json, 'publicationId')), page: _integer(_get(json, 'page')), version: _integer(_get(json, 'version')), format: json['format'] == null ? null : _string(json['format']), location: json['location'] == null ? null : _string(json['location']), progression: json['progression'] == null ? null : _integer(json['progression']));

  Map<String,dynamic> toJson() => {'publicationId': publicationId, 'page': page, 'version': version, if (format != null) 'format': format, if (location != null) 'location': location, if (progression != null) 'progression': progression};
}

class PublishingDeleteRequest {
  final int version;
  final String reviewId;
  final int reviewVersion;
  final String publicationId;
  final int publicationVersion;
  final String confirmation;

  const PublishingDeleteRequest({required this.version, required this.reviewId, required this.reviewVersion, required this.publicationId, required this.publicationVersion, required this.confirmation});

  factory PublishingDeleteRequest.fromJson(Map<String,dynamic> json) => PublishingDeleteRequest(version: _integer(_get(json, 'version')), reviewId: _string(_get(json, 'reviewId')), reviewVersion: _integer(_get(json, 'reviewVersion')), publicationId: _string(_get(json, 'publicationId')), publicationVersion: _integer(_get(json, 'publicationVersion')), confirmation: _string(_get(json, 'confirmation')));

  Map<String,dynamic> toJson() => {'version': version, 'reviewId': reviewId, 'reviewVersion': reviewVersion, 'publicationId': publicationId, 'publicationVersion': publicationVersion, 'confirmation': confirmation};
}

class PublishingDeleteResult {
  final String id;
  final bool deleted;

  const PublishingDeleteResult({required this.id, required this.deleted});

  factory PublishingDeleteResult.fromJson(Map<String,dynamic> json) => PublishingDeleteResult(id: _string(_get(json, 'id')), deleted: _boolean(_get(json, 'deleted')));

  Map<String,dynamic> toJson() => {'id': id, 'deleted': deleted};
}

class PublishingDeleteResultEnvelope {
  final PublishingDeleteResult data;

  const PublishingDeleteResultEnvelope({required this.data});

  factory PublishingDeleteResultEnvelope.fromJson(Map<String,dynamic> json) => PublishingDeleteResultEnvelope(data: PublishingDeleteResult.fromJson(_object(_get(json, 'data'))));

  Map<String,dynamic> toJson() => {'data': data.toJson()};
}

class PublishingReviewWithdrawal {
  final int version;
  final String reviewId;
  final int reviewVersion;

  const PublishingReviewWithdrawal({required this.version, required this.reviewId, required this.reviewVersion});

  factory PublishingReviewWithdrawal.fromJson(Map<String,dynamic> json) => PublishingReviewWithdrawal(version: _integer(_get(json, 'version')), reviewId: _string(_get(json, 'reviewId')), reviewVersion: _integer(_get(json, 'reviewVersion')));

  Map<String,dynamic> toJson() => {'version': version, 'reviewId': reviewId, 'reviewVersion': reviewVersion};
}

class PublishingCoreTitle {
  final String id;
  final String name;
  final String description;
  final List<String> authors;
  final String genre;
  final int version;

  const PublishingCoreTitle({required this.id, required this.name, required this.description, required this.authors, required this.genre, required this.version});

  factory PublishingCoreTitle.fromJson(Map<String,dynamic> json) => PublishingCoreTitle(id: _string(_get(json, 'id')), name: _string(_get(json, 'name')), description: _string(_get(json, 'description')), authors: _list(_get(json, 'authors')).map((item) => _string(item)).toList(), genre: _string(_get(json, 'genre')), version: _integer(_get(json, 'version')));

  Map<String,dynamic> toJson() => {'id': id, 'name': name, 'description': description, 'authors': authors.map((item) => item).toList(), 'genre': genre, 'version': version};
}

class PublishingWorkView {
  final PublishingCoreTitle title;
  final List<PublishingTitleView> contents;
  final String deleteToken;

  const PublishingWorkView({required this.title, required this.contents, required this.deleteToken});

  factory PublishingWorkView.fromJson(Map<String,dynamic> json) => PublishingWorkView(title: PublishingCoreTitle.fromJson(_object(_get(json, 'title'))), contents: _list(_get(json, 'contents')).map((item) => PublishingTitleView.fromJson(_object(item))).toList(), deleteToken: _string(_get(json, 'deleteToken')));

  Map<String,dynamic> toJson() => {'title': title.toJson(), 'contents': contents.map((item) => item.toJson()).toList(), 'deleteToken': deleteToken};
}

class PublishingContentRequest {
  final String contentType;
  final String language;
  final String description;

  const PublishingContentRequest({required this.contentType, required this.language, required this.description});

  factory PublishingContentRequest.fromJson(Map<String,dynamic> json) => PublishingContentRequest(contentType: _string(_get(json, 'contentType')), language: _string(_get(json, 'language')), description: _string(_get(json, 'description')));

  Map<String,dynamic> toJson() => {'contentType': contentType, 'language': language, 'description': description};
}

class PublishingWorkDelete {
  final String token;
  final String confirmation;

  const PublishingWorkDelete({required this.token, required this.confirmation});

  factory PublishingWorkDelete.fromJson(Map<String,dynamic> json) => PublishingWorkDelete(token: _string(_get(json, 'token')), confirmation: _string(_get(json, 'confirmation')));

  Map<String,dynamic> toJson() => {'token': token, 'confirmation': confirmation};
}

class FolioSummary {
  final String storyDate;
  final String audience;
  final String title;
  final List<String> themes;
  final int readingMinutes;
  final int likeCount;

  const FolioSummary({required this.storyDate, required this.audience, required this.title, required this.themes, required this.readingMinutes, required this.likeCount});

  factory FolioSummary.fromJson(Map<String,dynamic> json) => FolioSummary(storyDate: _string(_get(json, 'storyDate')), audience: _string(_get(json, 'audience')), title: _string(_get(json, 'title')), themes: _list(_get(json, 'themes')).map((item) => _string(item)).toList(), readingMinutes: _integer(_get(json, 'readingMinutes')), likeCount: _integer(_get(json, 'likeCount')));

  Map<String,dynamic> toJson() => {'storyDate': storyDate, 'audience': audience, 'title': title, 'themes': themes.map((item) => item).toList(), 'readingMinutes': readingMinutes, 'likeCount': likeCount};
}

class FolioStory {
  final String storyDate;
  final String audience;
  final String title;
  final List<String> themes;
  final int readingMinutes;
  final int likeCount;
  final String body;
  final List<String> sourceNames;
  final int wordCount;

  const FolioStory({required this.storyDate, required this.audience, required this.title, required this.themes, required this.readingMinutes, required this.likeCount, required this.body, required this.sourceNames, required this.wordCount});

  factory FolioStory.fromJson(Map<String,dynamic> json) => FolioStory(storyDate: _string(_get(json, 'storyDate')), audience: _string(_get(json, 'audience')), title: _string(_get(json, 'title')), themes: _list(_get(json, 'themes')).map((item) => _string(item)).toList(), readingMinutes: _integer(_get(json, 'readingMinutes')), likeCount: _integer(_get(json, 'likeCount')), body: _string(_get(json, 'body')), sourceNames: _list(_get(json, 'sourceNames')).map((item) => _string(item)).toList(), wordCount: _integer(_get(json, 'wordCount')));

  Map<String,dynamic> toJson() => {'storyDate': storyDate, 'audience': audience, 'title': title, 'themes': themes.map((item) => item).toList(), 'readingMinutes': readingMinutes, 'likeCount': likeCount, 'body': body, 'sourceNames': sourceNames.map((item) => item).toList(), 'wordCount': wordCount};
}

class FolioLike {
  final String storyDate;
  final String audience;
  final String visitor;

  const FolioLike({required this.storyDate, required this.audience, required this.visitor});

  factory FolioLike.fromJson(Map<String,dynamic> json) => FolioLike(storyDate: _string(_get(json, 'storyDate')), audience: _string(_get(json, 'audience')), visitor: _string(_get(json, 'visitor')));

  Map<String,dynamic> toJson() => {'storyDate': storyDate, 'audience': audience, 'visitor': visitor};
}

class FolioLikeCount {
  final int likeCount;

  const FolioLikeCount({required this.likeCount});

  factory FolioLikeCount.fromJson(Map<String,dynamic> json) => FolioLikeCount(likeCount: _integer(_get(json, 'likeCount')));

  Map<String,dynamic> toJson() => {'likeCount': likeCount};
}

class FolioStoryEnvelope {
  final List<FolioStory> data;

  const FolioStoryEnvelope({required this.data});

  factory FolioStoryEnvelope.fromJson(Map<String,dynamic> json) => FolioStoryEnvelope(data: _list(_get(json, 'data')).map((item) => FolioStory.fromJson(_object(item))).toList());

  Map<String,dynamic> toJson() => {'data': data.map((item) => item.toJson()).toList()};
}

class FolioSummaryEnvelope {
  final List<FolioSummary> data;

  const FolioSummaryEnvelope({required this.data});

  factory FolioSummaryEnvelope.fromJson(Map<String,dynamic> json) => FolioSummaryEnvelope(data: _list(_get(json, 'data')).map((item) => FolioSummary.fromJson(_object(item))).toList());

  Map<String,dynamic> toJson() => {'data': data.map((item) => item.toJson()).toList()};
}

class FolioLikeCountEnvelope {
  final FolioLikeCount data;

  const FolioLikeCountEnvelope({required this.data});

  factory FolioLikeCountEnvelope.fromJson(Map<String,dynamic> json) => FolioLikeCountEnvelope(data: FolioLikeCount.fromJson(_object(_get(json, 'data'))));

  Map<String,dynamic> toJson() => {'data': data.toJson()};
}
