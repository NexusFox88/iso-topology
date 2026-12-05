#!/usr/bin/env node
'use strict';
require('./launch.cjs').launch('isotopo-mcp').catch(err=>{console.error('iso-topology: '+err.message+'\nCheck network access to GitHub Releases, or use the native installation guide: https://iso-topology.mintlify.site/getting-started/01-install');process.exitCode=1;});
