'use client';
import { useEffect, useRef, useState } from 'react';
import type { PublishingTitleView } from '@wolly/api-client';
export type TitleAction = {
    kind: 'delete' | 'withdraw';
    view: PublishingTitleView;
};
export function TitleActionDialog({ action, busy, error, onCancel, onConfirm, onReload }: {
    action: TitleAction;
    busy: boolean;
    error: string;
    onCancel: () => void;
    onConfirm: () => void;
    onReload: () => void;
}) {
    const dialog = useRef<HTMLDialogElement>(null), [confirmation, setConfirmation] = useState('');
    useEffect(() => { const element = dialog.current!; element.showModal(); return () => element.close(); }, []);
    const deleting = action.kind === 'delete', live = !!action.view.publication, pending = action.view.review?.status === 'pending';
    return <dialog ref={dialog} className="title-action-dialog" aria-labelledby="title-action-heading" onCancel={event => { event.preventDefault(); if (!busy)
        onCancel(); }}><form onSubmit={event => { event.preventDefault(); onConfirm(); }}><p className="eyebrow">{deleting ? 'Remove a title' : 'Return to your draft'}</p><h2 id="title-action-heading">{deleting ? 'Delete title?' : 'Withdraw submission to edit?'}</h2><p className="action-title-name">{action.view.draft.name || 'Untitled draft'}</p>{deleting ? <><p>This removes the title from your Creator Hub. This action cannot be undone here.</p>{live && <p className="title-action-warning">The published edition will also be withdrawn from the Store and blocked from new reading requests. Copies readers already loaded or downloaded cannot be recalled.</p>}{pending && <p>The pending submission will be cancelled, so staff cannot approve it.</p>}<p className="action-retention-note">Publishing, rights and audit records and their files are retained. This deletes the title from active use; it does not erase its publication history.</p><label>Type DELETE to confirm<input name="deleteConfirmation" autoComplete="off" spellCheck={false} value={confirmation} onChange={event => setConfirmation(event.target.value)} disabled={busy}/></label></> : <><p>This cancels the pending staff review and unlocks the draft so you can update its details, manuscript and cover. Submit it again when you are ready.</p>{live && <p>The currently published edition stays available while you edit.</p>}</>}{error && <div role="alert"><p>{error}</p><button className="secondary" type="button" disabled={busy} onClick={onReload}>Reload latest title</button></div>}<div className="title-action-buttons"><button className="secondary" type="button" disabled={busy} onClick={onCancel}>Cancel</button><button className={deleting ? 'danger-button' : ''} disabled={busy || deleting && confirmation !== 'DELETE'}>{busy ? 'Please wait…' : deleting ? 'Delete title' : 'Withdraw and edit'}</button></div></form></dialog>;
}
