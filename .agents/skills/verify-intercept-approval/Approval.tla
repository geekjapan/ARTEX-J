---------------------------- MODULE Approval ----------------------------
EXTENDS Naturals, FiniteSets

CONSTANTS GuardPending, ReadAfterRegister, TimeoutReadsWinner, OnlyNotifyWinner,
          TurboRequiresWin

Humans == {"approve", "reject"}
Verdict(h) == IF h = "approve" THEN "allow" ELSE "deny"
Status(h) == IF h = "approve" THEN "allowed" ELSE "denied"

VARIABLES status, action, firstStatus, firstAction, wins, registered, mailbox,
          hp, success, captured, pc, result, saved, timeoutAction, cancelEnabled,
          turbo, turboCaptured
vars == <<status, action, firstStatus, firstAction, wins, registered, mailbox,
          hp, success, captured, pc, result, saved, timeoutAction, cancelEnabled,
          turbo, turboCaptured>>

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
    (* turbo: the call runs in a task scope whose ask Turbo may accept
       (TargetScope.turbo() is non-nil and the ask is not human-only). *)
    /\ turbo \in BOOLEAN /\ turboCaptured = FALSE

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
    /\ UNCHANGED <<registered, mailbox, captured, pc, result, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>


HumanTake(h) ==
    /\ hp[h] = "take"
    /\ captured' = [captured EXCEPT ![h] = registered /\ (success[h] \/ ~OnlyNotifyWinner)]
    /\ registered' = IF success[h] \/ ~OnlyNotifyWinner THEN FALSE ELSE registered
    /\ hp' = [hp EXCEPT ![h] = "send"]
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, mailbox,
                    success, pc, result, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>

HumanSend(h) ==
    /\ hp[h] = "send"
    /\ mailbox' = IF captured[h] THEN Verdict(h) ELSE mailbox
    /\ hp' = [hp EXCEPT ![h] = "done"]
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    success, captured, pc, result, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>

Insert ==
    /\ pc = "insert" /\ status' = "pending" /\ pc' = "register"
    /\ UNCHANGED <<action, firstStatus, firstAction, wins, registered, mailbox,
                    hp, success, captured, result, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>

Register ==
    /\ pc = "register" /\ registered' = TRUE /\ pc' = "read"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, mailbox,
                    hp, success, captured, result, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>

Read ==
    /\ pc = "read"
    /\ saved' = IF ReadAfterRegister /\ status # "pending" THEN action ELSE "none"
    /\ pc' = "afterRead"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, result, timeoutAction, cancelEnabled, turbo, turboCaptured>>

AfterRead ==
    /\ pc = "afterRead"
    /\ pc' = IF saved # "none" THEN "done" ELSE IF turbo THEN "turboTry" ELSE "wait"
    /\ result' = saved
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>

Receive ==
    /\ pc = "wait" /\ mailbox # "none"
    /\ pc' = "done" /\ result' = mailbox /\ mailbox' = "none"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    hp, success, captured, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>

(* The wait loop polls Turbo while it waits (the turboPoll case of the select). *)
TurboPoll ==
    /\ pc = "wait" /\ turbo /\ pc' = "turboTry"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, result, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>

(* turbo() && turboAccept(): the mode is read live, so each attempt may find it
   off (modeOn = FALSE) and leave the row as it was. With the mode on,
   ResolveInterceptTurbo settles the row in one transaction whose UPDATE carries
   the same status='pending' guard as every other resolution. An attempt that
   does not win (ErrAlreadyDecided, ErrTurboNotApplied) goes back to waiting. *)
TurboTry ==
    /\ pc = "turboTry"
    /\ \E modeOn \in BOOLEAN :
          IF modeOn /\ (status = "pending" \/ ~GuardPending)
             THEN /\ Resolve("allowed", "allow") /\ pc' = "turboTake"
             ELSE /\ UNCHANGED <<status, action, firstStatus, firstAction, wins>>
                  /\ pc' = IF modeOn /\ ~TurboRequiresWin THEN "turboTake" ELSE "wait"
    /\ UNCHANGED <<registered, mailbox, hp, success, captured, result, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>

(* decide() wakes the waiters after its resolution: pendingManager.resolve takes
   the channels under the mutex, then sends after unlocking. *)
TurboTake ==
    /\ pc = "turboTake"
    /\ turboCaptured' = registered /\ registered' = FALSE /\ pc' = "turboSend"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, mailbox,
                    hp, success, captured, result, saved, timeoutAction, cancelEnabled, turbo>>

TurboSend ==
    /\ pc = "turboSend"
    /\ mailbox' = IF turboCaptured THEN "allow" ELSE mailbox
    /\ saved' = "allow" /\ pc' = "return"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    hp, success, captured, result, timeoutAction, cancelEnabled, turbo, turboCaptured>>

Timeout ==
    /\ pc = "wait" /\ timeoutAction # "disabled"
    /\ pc' = "timeoutResolve"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, result, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>

TimeoutResolve ==
    /\ pc = "timeoutResolve"
    /\ IF status = "pending" \/ ~GuardPending
          THEN /\ Resolve("timeout", timeoutAction)
               /\ saved' = timeoutAction /\ pc' = "return"
          ELSE /\ UNCHANGED <<status, action, firstStatus, firstAction, wins>>
               /\ saved' = IF TimeoutReadsWinner THEN "none" ELSE timeoutAction
               /\ pc' = IF TimeoutReadsWinner THEN "timeoutRead" ELSE "return"
    /\ UNCHANGED <<registered, mailbox, hp, success, captured, result, timeoutAction, cancelEnabled, turbo, turboCaptured>>

TimeoutRead ==
    /\ pc = "timeoutRead" /\ saved' = action /\ pc' = "return"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, result, timeoutAction, cancelEnabled, turbo, turboCaptured>>

Return ==
    /\ pc = "return" /\ result' = saved /\ pc' = "done"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>

Cancel ==
    /\ pc = "wait" /\ cancelEnabled /\ pc' = "cancelResolve"
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, registered,
                    mailbox, hp, success, captured, result, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>

CancelResolve ==
    /\ pc = "cancelResolve"
    /\ IF status = "pending" \/ ~GuardPending
          THEN Resolve("denied", "deny")
          ELSE UNCHANGED <<status, action, firstStatus, firstAction, wins>>
    /\ result' = "deny" /\ pc' = "done"
    /\ UNCHANGED <<registered, mailbox, hp, success, captured, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>


Cleanup ==
    /\ pc = "done" /\ registered
    /\ registered' = FALSE
    /\ UNCHANGED <<status, action, firstStatus, firstAction, wins, mailbox,
                    hp, success, captured, pc, result, saved, timeoutAction, cancelEnabled, turbo, turboCaptured>>

Finished == pc = "done" /\ \A h \in Humans : hp[h] = "done"
Next == Insert \/ Register \/ Read \/ AfterRead \/ Receive \/ Timeout
        \/ TimeoutResolve \/ TimeoutRead \/ Return \/ Cancel \/ CancelResolve
        \/ TurboPoll \/ TurboTry \/ TurboTake \/ TurboSend
        \/ Cleanup \/ (\E h \in Humans : HumanResolve(h) \/ HumanTake(h) \/ HumanSend(h))
        \/ (Finished /\ UNCHANGED vars)

FirstDecisionWins == wins <= 1 /\ (wins = 0 \/ (status = firstStatus /\ action = firstAction))
NoUnapprovedReturn == result = "allow" => firstAction = "allow"
(* The Turbo poll makes the wait a loop, so fairness of Next alone no longer
   forces progress. Each human call completes once started, and a decision that
   is waiting in the channel is eventually received: Go's select picks among its
   ready cases at random, which is strong fairness for Receive. *)
Spec == Init /\ [][Next]_vars /\ WF_vars(Next) /\ SF_vars(Receive)
        /\ \A h \in Humans : WF_vars(HumanResolve(h)) /\ WF_vars(HumanTake(h)) /\ WF_vars(HumanSend(h))
Terminates == <>(pc = "done")
=============================================================================
