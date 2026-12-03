(defun main () 
    (defun lsize (lst) 
        (let ((size 0))
            (dolist (_ lst)
                (+ size 1))
            (size)))

    (let ((lines (uiop:read-file-lines "input.txt")))
    (lsize lines)))

(sb-ext:save-lisp-and-die "three"
:executable t
:toplevel 'main)

