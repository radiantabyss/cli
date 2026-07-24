<?php
namespace App\Domains\__NAMESPACE__\Actions;

use Illuminate\Routing\Controller as Action;
use RA\Response;
use App\Models as Model;
use App\Domains\__NAMESPACE__\Presenters\Presenter;
use App\Domains\__NAMESPACE__\Transformers\PatchTransformer;
use App\Domains\__NAMESPACE__\Validators\PatchValidator;

class PatchAction extends Action
{
    public function run($id) {
        $data = \Request::all();

        //validate request
        $validation = PatchValidator::run($data);
        if ( $validation !== true ) {
            return Response::error($validation);
        }

        $data = PatchTransformer::run($data);
        $item = Model\__MODEL_NAME__::find($id);
        $item->update($data);
        $item = Presenter::run($item);

        return Response::success(compact('item'));
    }
}