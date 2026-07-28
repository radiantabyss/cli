<?php
namespace App\Domains\__NAMESPACE__\Actions;

use Illuminate\Routing\Controller as Action;
use RA\Response;
use App\Models as Model;
use App\Domains\__NAMESPACE__\Presenters\EditPresenter;

class EditAction extends Action
{
    public function run($id) {
        $item = Model\__MODEL_NAME__::find($id);

        if ( !$item ) {
            return Response::error(__('__ITEM_NAME__ not found.'));
        }

        $item = EditPresenter::run($item);

        return Response::success(compact('item'));
    }
}