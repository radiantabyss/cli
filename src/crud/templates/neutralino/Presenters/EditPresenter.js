<?php
let self = {
    run(item) {
        delete item.created_at;
        delete item.updated_at;

        return item;
    },
}