#!/bin/sh
# OSC 8 fixture for scripts/cdp-link.cjs: one link @cplieger/ui/link's gate
# admits and two it refuses, then a marker, then it idles. The labels are not
# URLs, so the server's autolinker leaves them alone. The admitted URI carries
# the default :443 port on purpose: the gate normalises it to
# https://example.com/ok, so cdp-link.cjs's href check catches a renderer that
# opens the raw URI instead of the gate's href. Not production.
printf 'admitted: \033]8;;https://example.com:443/ok\033\\open-ok\033]8;;\033\\\r\n'
printf 'refused scheme: \033]8;;javascript:alert(1)\033\\open-js\033]8;;\033\\\r\n'
printf 'refused user info: \033]8;;https://user@example.com/\033\\open-user\033]8;;\033\\\r\n'
printf 'LINKS-DONE\r\n'
while true; do
  sleep 3600
done
