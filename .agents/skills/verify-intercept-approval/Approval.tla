---------------------------- MODULE Approval ----------------------------
EXTENDS Naturals, FiniteSets

CONSTANTS GuardPending, ReadAfterRegister, TimeoutReadsWinner, OnlyNotifyWinner

Humans == {"approve", "reject"}
Verdict(h) == IF h = "approve" THEN "allow" ELSE "deny"
Status(h) == IF h = "approve" THEN "allowed" ELSE "denied"

VARIABLES status, action, firstStatus, firstAction, wins, registered, mailbox,
          hp, success, captured, pc, result, saved, timeoutAction, cancelEnabled
vars == <<status, action, firstStatus, firstAction, wins, registered, mailbox,
          hp, success, captured, pc, result, saved, timeoutAction, cancelEnabled>>

Init ==
    /\ status = "absent" /\ action = "none"
    /\ firstStatus = "none" /\ firstAction = "none" /\ wins = 0
    /\ registered = FALSE /\ mailbox = "none"
    /\ hp = [h \in Humans |-> "resolve"]
    /\ success = [h \in Humans |-> FALSE]
    /\ captured = [h \in Humans |-> FALSE]
    /\ pc = "insert" /\ result = "none" /\ saved = "none"
    /\ timeoutAction \in {"allow", "deny", "disabled"}
    /\ cancelEnabled \in BOOLEAN

(* Each Resolve is one PostgreSQL UPDATE statement, not a read/write pair. *)
Resolve(s, a) ==
    /\ status' = s /\ action' = a /\ wins' = wins + 1
    /\ firstStatus' = IF wins = 0 THEN s ELSE firstStatus
    /\ firstAction' = IF wins = 0 THEN a ELSE firstAction

HumanResolve(h) ==
    /\ status # "absent" /\ hp[h] = "resolve"
    /\ IF status = "pending" \/ ~GuardPending
          THEN /\ Resolve(Status(h), Verdict(h))
               /\ success' = [success EXCEPT ![h] = TRUE]
          ELSE /\ UNCHANGED <<status, action, wins, firstStatus, firstAction>>
               /\ success' = [success EXCEPT ![h] = FALSE]
    /\ hp' = [hp EXCEPT ![h] = "take"]
    /\ UNCHANGED <<registered, mailbox, captured, pc, result, saved, timeoutAction, cancelEnabled>>


HumanTake(h) ==
    /\ hp[h] = "take"
    /\ captured' = [captured EXCEPT ![h] = registered /\ (success[h] \/ ~OnlyNotifyWinner)]
    /\ registered' = IF success[h] \/ ~OnlyNotifyWinner THEN FALSE ELSE registered
    /\ hp' = [hp EXCEPT ![h] = "send"]
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, mailbox,
                    success, pc, result, saved, timeoutAction, cancelEnabled>>

HumanSend(h) ==
    /\ hp[h] = "send"
    /\ mailbox' = IF captured[h] THEN Verdict(h) ELSE mailbox
    /\ hp' = [hp EXCEPT ![h] = "done"]
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    success, captured, pc, result, saved, timeoutAction, cancelEnabled>>

Insert ==
    /\ pc = "insert" /\ status' = "pending" /\ pc' = "register"
    /\ UNCHANGED <<action, firstStatus, firstAction, wins, registered, mailbox,
                    hp, success, captured, result, saved, timeoutAction, cancelEnabled>>

Register ==
    /\ pc = "register" /\ registered' = TRUE /\ pc' = "read"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, mailbox,
                    hp, success, captured, result, saved, timeoutAction, cancelEnabled>>

Read ==
    /\ pc = "read"
    /\ saved' = IF ReadAfterRegister /\ status # "pending" THEN action ELSE "none"
    /\ pc' = "afterRead"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, result, timeoutAction, cancelEnabled>>

AfterRead ==
    /\ pc = "afterRead"
    /\ pc' = IF saved # "none" THEN "done" ELSE "wait"
    /\ result' = saved
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, saved, timeoutAction, cancelEnabled>>

Receive ==
    /\ pc = "wait" /\ mailbox # "none"
    /\ pc' = "done" /\ result' = mailbox /\ mailbox' = "none"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    hp, success, captured, saved, timeoutAction, cancelEnabled>>

Timeout ==
    /\ pc = "wait" /\ timeoutAction # "disabled"
    /\ pc' = "timeoutResolve"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, result, saved, timeoutAction, cancelEnabled>>

TimeoutResolve ==
    /\ pc = "timeoutResolve"
    /\ IF status = "pending" \/ ~GuardPending
          THEN /\ Resolve("timeout", timeoutAction)
               /\ saved' = timeoutAction /\ pc' = "return"
          ELSE /\ UNCHANGED <<status, action, firstStatus, firstAction, wins>>
               /\ saved' = IF TimeoutReadsWinner THEN "none" ELSE timeoutAction
               /\ pc' = IF TimeoutReadsWinner THEN "timeoutRead" ELSE "return"
    /\ UNCHANGED <<registered, mailbox, hp, success, captured, result, timeoutAction, cancelEnabled>>

TimeoutRead ==
    /\ pc = "timeoutRead" /\ saved' = action /\ pc' = "return"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, result, timeoutAction, cancelEnabled>>

Return ==
    /\ pc = "return" /\ result' = saved /\ pc' = "done"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, saved, timeoutAction, cancelEnabled>>

Cancel ==
    /\ pc = "wait" /\ cancelEnabled /\ pc' = "cancelResolve"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, result, saved, timeoutAction, cancelEnabled>>

CancelResolve ==
    /\ pc = "cancelResolve"
    /\ IF status = "pending" \/ ~GuardPending
          THEN Resolve("denied", "deny")
          ELSE UNCHANGED <<status, action, firstStatus, firstAction, wins>>
    /\ result' = "deny" /\ pc' = "done"
    /\ UNCHANGED <<registered, mailbox, hp, success, captured, saved, timeoutAction, cancelEnabled>>


Cleanup ==
    /\ pc = "done" /\ registered
    /\ registered' = FALSE
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, mailbox,
                    hp, success, captured, pc, result, saved, timeoutAction, cancelEnabled>>

Finished == pc = "done" /\ \A h \in Humans : hp[h] = "done"
Next == Insert \/ Register \/ Read \/ AfterRead \/ Receive \/ Timeout
        \/ TimeoutResolve \/ TimeoutRead \/ Return \/ Cancel \/ CancelResolve
        \/ Cleanup \/ (\E h \in Humans : HumanResolve(h) \/ HumanTake(h) \/ HumanSend(h))
        \/ (Finished /\ UNCHANGED vars)

FirstDecisionWins == wins <= 1 /\ (wins = 0 \/ (status = firstStatus /\ action = firstAction))
NoUnapprovedReturn == result = "allow" => firstAction = "allow"
Spec == Init /\ [][Next]_vars /\ WF_vars(Next)
Terminates == <>(pc = "done")
=============================================================================
