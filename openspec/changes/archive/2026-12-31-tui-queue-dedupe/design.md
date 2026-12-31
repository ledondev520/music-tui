# Design
- Add `actionQueueDedupe ActionID = "queue.dedupe"` with `b(actionQueueDedupe, []string{"D"}, "D", "D", "hint_dedupe", "action_queue_dedupe", groupObject, 46, allScopes(scopeOverlayQueue))`.
- i18n keys (EN/ZH): `action_queue_dedupe`, `hint_dedupe` ("Dedupe"/"去重"), `queue_deduped` ("Removed %d duplicate tracks from the queue"/"已移除 %d 条重复队列曲目").
- handleQueueAction case: compute deduped IDs (seen set, keep first); if removed == 0 return nil; snapshot undoQueueClear{kind: undoQueueRemoveOp-like new undoQueueDedupeOp, ids: old copy, expected: deduped, cursor: realCursor}; set a.ids = deduped; clear filter; cursor 0; scroll 0; status message.
- undoQueueClear switch includes undoQueueDedupeOp in the expected-check branch.
