<?php
/**
 * Plugin Name: iso-topology
 * Description: Preview a diagram in the browser and add a static PNG to a post.
 * Version: 0.1.0
 * Requires at least: 6.5
 * License: Apache-2.0
 */

defined( 'ABSPATH' ) || exit;

add_action( 'init', static function () {
    wp_register_script(
        'iso-topology-editor',
        plugins_url( 'editor.js', __FILE__ ),
        array( 'wp-blocks', 'wp-element', 'wp-components', 'wp-block-editor', 'wp-api-fetch', 'wp-data' ),
        '0.1.0',
        true
    );
    register_block_type( __DIR__ );
} );
